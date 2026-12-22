package env

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	common "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/common"
	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"
)

func ptr[T any](v T) *T { return &v }

func stringList(values ...string) types.List {
	elements := make([]attr.Value, 0, len(values))
	for _, v := range values {
		elements = append(elements, types.StringValue(v))
	}
	return types.ListValueMust(types.StringType, elements)
}

func minimalClusterModel() GCPEnvClickHouseClusterModel {
	return GCPEnvClickHouseClusterModel{
		Image:    types.StringUnknown(),
		NodeType: types.StringValue("n2d-standard-2"),
		Zones:    types.ListUnknown(types.StringType),
		Shards:   types.Int64Value(1),
		Replicas: types.Int64Value(1),
		Stopped:  types.BoolValue(false),
		Keeper:   types.StringNull(),
		Disk:     &GCPEnvClickHouseDiskModel{SizeGiB: types.Int64Value(100)},
	}
}

func minimalClusterSpec(name string) *sdk.GCPEnvSpecFragment_ClickHouseClusters {
	return &sdk.GCPEnvSpecFragment_ClickHouseClusters{
		Name:        name,
		Image:       "altinity/clickhouse-server:25.8",
		MachineType: "n2d-standard-2",
		Zones:       []string{"us-east1-b"},
		Shards:      1,
		Replicas:    1,
		Disk:        sdk.GCPEnvSpecFragment_ClickHouseClusters_Disk{SizeInGiB: 100},
	}
}

func TestClickHouseClustersToSDK(t *testing.T) {
	cluster := minimalClusterModel()
	cluster.Keeper = types.StringValue("keeper")
	cluster.ExtraDisks = map[string]GCPEnvClickHouseDiskModel{"disk2": {SizeGiB: types.Int64Value(50)}}
	cluster.Users = map[string]common.ClickHouseUserModel{"app": {
		Profile:   types.StringValue("readonly"),
		Databases: stringList("db"),
		Grants:    types.ListNull(types.StringType),
		Password:  &common.ClickHouseUserPasswordModel{Type: types.StringValue("SHA256_HEX"), EncValue: types.StringValue("enc")},
	}}
	cluster.Profiles = map[string]common.ClickHouseProfileModel{"readonly": {
		Settings: map[string]types.String{"readonly": types.StringValue("1"), "max_threads": types.StringValue("2")},
	}}
	cluster.ServerSettings = map[string]types.String{"max_connections": types.StringValue("100")}

	got, diags := clickHouseClustersToSDK(context.Background(), map[string]GCPEnvClickHouseClusterModel{"ch": cluster})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}

	want := []*sdk.GCPEnvClickHouseClusterSpecInput{{
		Name:        "ch",
		MachineType: "n2d-standard-2",
		Shards:      ptr(int64(1)),
		Replicas:    ptr(int64(1)),
		Stopped:     ptr(false),
		Keeper:      ptr("keeper"),
		Disk:        &sdk.GCPEnvClickHouseClusterDiskSpecInput{SizeInGiB: 100},
		ExtraDisks:  []*sdk.GCPEnvClickHouseNamedDiskSpecInput{{Name: "disk2", SizeInGiB: 50}},
		Users: []*sdk.GCPEnvClickHouseUserSpecInput{{
			Name:      "app",
			Profile:   ptr("readonly"),
			Databases: []*sdk.GCPEnvClickHouseUserDatabaseSpecInput{{Name: "db"}},
			Password:  &sdk.GCPEnvClickHouseUserPasswordSpecInput{Type: sdk.GCPEnvClickHouseUserPasswordTypeSha256Hex, EncValue: ptr("enc")},
		}},
		Profiles: []*sdk.GCPEnvClickHouseProfileSpecInput{{
			Name:     "readonly",
			Settings: []*sdk.GCPEnvClickHouseProfileSettingSpecInput{{Key: "max_threads", Value: ptr("2")}, {Key: "readonly", Value: ptr("1")}},
		}},
		ServerSettings: []*sdk.GCPEnvClickHouseServerSettingSpecInput{{Key: "max_connections", Value: ptr("100")}},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("unexpected input:\n got %#v\nwant %#v", got[0], want[0])
	}
}

func TestClickHouseKeepersToSDK(t *testing.T) {
	got, diags := clickHouseKeepersToSDK(context.Background(), map[string]GCPEnvClickHouseKeeperModel{"keeper": {
		NodeType: types.StringValue("e2-standard-2"),
		Zones:    stringList("us-east1-b"),
		Replicas: types.Int64Value(3),
		Stopped:  types.BoolUnknown(),
		Disk:     &GCPEnvClickHouseDiskModel{SizeGiB: types.Int64Value(10)},
	}})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}

	want := []*sdk.GCPEnvClickHouseKeeperSpecInput{{
		Name:        "keeper",
		MachineType: "e2-standard-2",
		Zones:       []string{"us-east1-b"},
		Replicas:    ptr(int64(3)),
		Disk:        &sdk.GCPEnvClickHouseKeeperDiskSpecInput{SizeInGiB: 10},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("unexpected input:\n got %#v\nwant %#v", got[0], want[0])
	}
}

func TestClickHouseToModelKeepsOnlyOwnedEntriesAndEchoesNulls(t *testing.T) {
	prior := map[string]GCPEnvClickHouseClusterModel{"ch": minimalClusterModel()}
	console := minimalClusterSpec("console-ch")
	owned := minimalClusterSpec("ch")
	owned.Users = []*sdk.GCPEnvSpecFragment_ClickHouseClusters_Users{{Name: "default"}}

	got, diags := clickHouseClustersToModel(prior, []*sdk.GCPEnvSpecFragment_ClickHouseClusters{console, owned})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if len(got) != 1 {
		t.Fatalf("expected only the owned cluster, got %v", got)
	}

	ch := got["ch"]
	if ch.NodeType.ValueString() != "n2d-standard-2" || ch.Disk.SizeGiB.ValueInt64() != 100 || ch.Image.ValueString() != "altinity/clickhouse-server:25.8" {
		t.Errorf("unexpected cluster: %#v", ch)
	}
	if !ch.Keeper.IsNull() {
		t.Errorf("no Keeper must read back null, got %v", ch.Keeper)
	}
	if ch.ExtraDisks != nil || ch.Users != nil || ch.Profiles != nil || ch.Quotas != nil || ch.ServerSettings != nil {
		t.Errorf("collections the config omitted must stay null, got %#v", ch)
	}

	emptyUsers := minimalClusterModel()
	emptyUsers.Users = map[string]common.ClickHouseUserModel{}
	got, _ = clickHouseClustersToModel(map[string]GCPEnvClickHouseClusterModel{"ch": emptyUsers}, []*sdk.GCPEnvSpecFragment_ClickHouseClusters{owned})
	if users := got["ch"].Users; users == nil || len(users) != 0 {
		t.Errorf("an empty users map must stay empty, not null, got %#v", users)
	}

	if got, _ := clickHouseClustersToModel(nil, []*sdk.GCPEnvSpecFragment_ClickHouseClusters{console}); got != nil {
		t.Errorf("an omitted clickhouse_clusters must stay null, got %#v", got)
	}
	if got := clickHouseKeepersToModel(nil, []*sdk.GCPEnvSpecFragment_ClickHouseKeepers{{Name: "console-keeper"}}); got != nil {
		t.Errorf("an omitted clickhouse_keepers must stay null, got %#v", got)
	}
}

func TestClickHouseDataSourceModelReportsEverythingWithEmptyCollections(t *testing.T) {
	clusters, diags := clickHouseClustersToDataSourceModel([]*sdk.GCPEnvSpecFragment_ClickHouseClusters{minimalClusterSpec("console-ch")})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	ch, ok := clusters["console-ch"]
	if !ok {
		t.Fatalf("expected the console cluster listed, got %v", clusters)
	}
	if ch.ExtraDisks == nil || ch.Users == nil || ch.Profiles == nil || ch.Quotas == nil || ch.ServerSettings == nil {
		t.Errorf("data source collections must be empty, not null, got %#v", ch)
	}

	if got, _ := clickHouseClustersToDataSourceModel(nil); got == nil {
		t.Error("an env without clusters must be an empty map, not null")
	}
	if got := clickHouseKeepersToDataSourceModel(nil); got == nil {
		t.Error("an env without keepers must be an empty map, not null")
	}
}

func TestToModelLeavesOmittedClickHouseNull(t *testing.T) {
	var model GCPEnvModel
	spec := &sdk.GCPEnvSpecFragment{ClickHouseClusters: []*sdk.GCPEnvSpecFragment_ClickHouseClusters{minimalClusterSpec("console-ch")}}

	if diags := model.toModel(sdk.GetGCPEnv_GCPEnv{Name: "env", Spec: spec}); diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if model.ClickHouseClusters != nil || model.ClickHouseKeepers != nil {
		t.Errorf("omitted ClickHouse maps must stay null, got %#v / %#v", model.ClickHouseClusters, model.ClickHouseKeepers)
	}
}

func TestUpdatePatchesOnlyWhatTerraformChanges(t *testing.T) {
	keeper := GCPEnvClickHouseKeeperModel{
		NodeType: types.StringValue("e2-standard-2"),
		Replicas: types.Int64Value(1),
		Disk:     &GCPEnvClickHouseDiskModel{SizeGiB: types.Int64Value(10)},
	}
	var prior GCPEnvModel
	prior.ClickHouseClusters = map[string]GCPEnvClickHouseClusterModel{"same": minimalClusterModel(), "grown": minimalClusterModel(), "dropped": minimalClusterModel()}
	prior.ClickHouseKeepers = map[string]GCPEnvClickHouseKeeperModel{"keeper": keeper, "old-keeper": keeper}

	grown := minimalClusterModel()
	grown.Disk = &GCPEnvClickHouseDiskModel{SizeGiB: types.Int64Value(200)}
	var planned GCPEnvModel
	planned.ClickHouseClusters = map[string]GCPEnvClickHouseClusterModel{"same": minimalClusterModel(), "grown": grown}
	planned.ClickHouseKeepers = map[string]GCPEnvClickHouseKeeperModel{"keeper": keeper}

	_, update, diags := planned.toSDK(context.Background(), &prior, common.ClickHouseNames{})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if update.Spec.ClickHouseClusters != nil || update.Spec.ClickHouseKeepers != nil {
		t.Error("the replace-all lists would delete console entries; only patches may be sent")
	}

	clusters := update.Spec.ClickHouseClustersPatch
	if clusters == nil || len(clusters.Replace) != 1 || clusters.Replace[0].Name != "grown" || clusters.Replace[0].Disk.SizeInGiB != 200 {
		t.Errorf("expected only the changed cluster replaced, got %#v", clusters)
	}
	if clusters == nil || !reflect.DeepEqual(clusters.Delete, []string{"dropped"}) {
		t.Errorf("expected the dropped cluster deleted, got %#v", clusters)
	}
	keepers := update.Spec.ClickHouseKeepersPatch
	if keepers == nil || keepers.Replace != nil || !reflect.DeepEqual(keepers.Delete, []string{"old-keeper"}) {
		t.Errorf("expected only the dropped Keeper deleted, got %#v", keepers)
	}

	_, update, _ = prior.toSDK(context.Background(), &prior, common.ClickHouseNames{})
	if update.Spec.ClickHouseClustersPatch != nil || update.Spec.ClickHouseKeepersPatch != nil {
		t.Error("an unchanged config must send no patch")
	}
}

func TestGCPModifyPlanRefusesClickHouseDataLoss(t *testing.T) {
	ctx := context.Background()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("expected no env read when no names change")
	}))
	t.Cleanup(srv.Close)
	res := newGCPResource(sdk.NewClient(srv.Client(), srv.URL, nil))

	sresp := &resource.SchemaResponse{}
	res.Schema(ctx, resource.SchemaRequest{}, sresp)
	objType, ok := sresp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("schema type is not a tftypes.Object")
	}
	nullObject := func(objType tftypes.Object, override map[string]tftypes.Value) tftypes.Value {
		vals := map[string]tftypes.Value{}
		for name, at := range objType.AttributeTypes {
			vals[name] = tftypes.NewValue(at, nil)
		}
		for name, v := range override {
			vals[name] = v
		}
		return tftypes.NewValue(objType, vals)
	}
	env := func(allow bool, shards int64) tftypes.Value {
		mapType, _ := objType.AttributeTypes["clickhouse_clusters"].(tftypes.Map)
		clusterType, ok := mapType.ElementType.(tftypes.Object)
		if !ok {
			t.Fatalf("expected clickhouse_clusters to be a map of objects, got %T", objType.AttributeTypes["clickhouse_clusters"])
		}
		cluster := nullObject(clusterType, map[string]tftypes.Value{"shards": tftypes.NewValue(tftypes.Number, shards)})
		return nullObject(objType, map[string]tftypes.Value{
			"name":                       tftypes.NewValue(tftypes.String, "env"),
			"allow_clickhouse_data_loss": tftypes.NewValue(tftypes.Bool, allow),
			"clickhouse_clusters":        tftypes.NewValue(mapType, map[string]tftypes.Value{"ch": cluster}),
		})
	}
	run := func(state, plan tftypes.Value) *resource.ModifyPlanResponse {
		resp := &resource.ModifyPlanResponse{Plan: tfsdk.Plan{Raw: plan, Schema: sresp.Schema}}
		res.ModifyPlan(ctx, resource.ModifyPlanRequest{
			Config: tfsdk.Config{Raw: plan, Schema: sresp.Schema},
			State:  tfsdk.State{Raw: state, Schema: sresp.Schema},
			Plan:   tfsdk.Plan{Raw: plan, Schema: sresp.Schema},
		}, resp)
		return resp
	}

	if resp := run(env(false, 2), env(false, 1)); len(resp.Diagnostics.Errors()) != 1 {
		t.Errorf("expected lowering shards refused, got %v", resp.Diagnostics)
	}
	if resp := run(env(false, 2), env(true, 1)); resp.Diagnostics.HasError() || len(resp.Diagnostics.Warnings()) != 1 {
		t.Errorf("expected an allowed loss to warn, got %v", resp.Diagnostics)
	}
	if resp := run(env(false, 2), env(false, 3)); len(resp.Diagnostics) != 0 {
		t.Errorf("expected raising shards to pass clean, got %v", resp.Diagnostics)
	}
}

func TestGCPUpdateRefusesStaleEnv(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":{"gcpEnv":{"name":"env","specRevision":200,"spec":{"clickHouseClusters":[{"name":"ch"}]}}}}`)
	}))
	t.Cleanup(srv.Close)
	r := newGCPResource(sdk.NewClient(srv.Client(), srv.URL, nil))

	clusters := map[string]GCPEnvClickHouseClusterModel{"ch": minimalClusterModel()}
	validate := func(priorRevision int64) diag.Diagnostics {
		return common.ValidateClickHouseUpdate(context.Background(), "env", types.BoolValue(false), types.Int64Value(priorRevision), true,
			clusters, clusters, map[string]GCPEnvClickHouseKeeperModel(nil), nil, r.readEnvClickHouse)
	}

	if diags := validate(100); len(diags.Errors()) != 1 || !strings.Contains(diags.Errors()[0].Detail(), "spec revision 100, now 200") {
		t.Errorf("expected the stale env refused, got %v", diags)
	}
	if diags := validate(200); diags.HasError() {
		t.Errorf("expected a current env to pass, got %v", diags)
	}
}

func TestClickHouseBackupRoundTrip(t *testing.T) {
	ctx := context.Background()
	cluster := minimalClusterModel()
	cluster.Backup = &common.ClickHouseBackupModel{Enabled: types.BoolValue(false)}

	input, diags := clickHouseClustersToSDK(ctx, map[string]GCPEnvClickHouseClusterModel{"ch": cluster})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if input[0].Backup == nil || input[0].Backup.Enabled {
		t.Errorf("expected backups disabled to be sent, got %#v", input[0].Backup)
	}

	cluster.Backup = &common.ClickHouseBackupModel{Enabled: types.BoolUnknown()}
	if input, _ := clickHouseClustersToSDK(ctx, map[string]GCPEnvClickHouseClusterModel{"ch": cluster}); input[0].Backup != nil {
		t.Errorf("an unknown backup must not be sent, got %#v", input[0].Backup)
	}

	spec := minimalClusterSpec("ch")
	spec.Backup.Enabled = true
	if got := clickHouseClusterToModel(GCPEnvClickHouseClusterModel{}, spec); got.Backup == nil || !got.Backup.Enabled.ValueBool() {
		t.Errorf("expected backups read as enabled, got %#v", got.Backup)
	}
}

func TestClickHouseConnectivityRoundTrip(t *testing.T) {
	spec := minimalClusterSpec("ch")
	spec.Connectivity = sdk.GCPEnvSpecFragment_ClickHouseClusters_Connectivity{
		SourceIPRanges:  []string{"203.0.113.0/24"},
		HostnameAliases: []string{"alias"},
	}
	cluster := clickHouseClusterToModel(GCPEnvClickHouseClusterModel{}, spec)
	input, diags := clickHouseClustersToSDK(t.Context(), map[string]GCPEnvClickHouseClusterModel{"ch": cluster})
	require.Empty(t, diags)
	require.Len(t, input, 1)
	c := input[0].Connectivity
	require.NotNil(t, c)
	require.Equal(t, spec.Connectivity.SourceIPRanges, c.SourceIPRanges.Value())
	require.Equal(t, spec.Connectivity.HostnameAliases, c.HostnameAliases.Value())
}

func newPrivateState[T any](field *T) {
	v := reflect.ValueOf(field).Elem()
	v.Set(reflect.New(v.Type().Elem()))
}

// The shared flows are tested on env_aws; this checks that every operation of this resource goes through them.
func TestGCPClickHouseLifecycle(t *testing.T) {
	ctx := t.Context()
	const spec = `{"clickHouseClusters":[{"name":"ch","shards":1},{"name":"console-ch"}],"clickHouseKeepers":[{"name":"keeper"},{"name":"console-keeper"}]}`
	var sent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.Contains(string(body), "mutation CreateGCPEnv"):
			sent = string(body)
			fmt.Fprintf(w, `{"data":{"createGCPEnv":{"specRevision":1,"spec":%s}}}`, spec)
		case strings.Contains(string(body), "mutation UpdateGCPEnv"):
			sent = string(body)
			fmt.Fprint(w, `{"data":{"updateGCPEnv":{"specRevision":2,"spec":{"clickHouseClusters":[{"name":"console-ch"}],"clickHouseKeepers":[{"name":"console-keeper"}]}}}}`)
		default:
			fmt.Fprintf(w, `{"data":{"gcpEnv":{"name":"env","specRevision":1,"spec":%s}}}`, spec)
		}
	}))
	t.Cleanup(srv.Close)
	r := newGCPResource(sdk.NewClient(srv.Client(), srv.URL, nil))

	var schema resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schema)
	null := tftypes.NewValue(schema.Schema.Type().TerraformType(ctx), nil)
	plan := func(clusters map[string]GCPEnvClickHouseClusterModel, keepers map[string]GCPEnvClickHouseKeeperModel) tfsdk.Plan {
		t.Helper()
		p := tfsdk.Plan{Schema: schema.Schema, Raw: null}
		for attribute, value := range map[string]any{"name": "env", "allow_clickhouse_data_loss": true, "clickhouse_clusters": clusters, "clickhouse_keepers": keepers} {
			require.Empty(t, p.SetAttribute(ctx, path.Root(attribute), value))
		}
		return p
	}
	requireOwned := func(s tfsdk.State, clusters, keepers []string) {
		t.Helper()
		for attribute, want := range map[string][]string{"clickhouse_clusters": clusters, "clickhouse_keepers": keepers} {
			var m types.Map
			require.Empty(t, s.GetAttribute(ctx, path.Root(attribute), &m))
			require.False(t, m.IsNull(), attribute)
			require.ElementsMatch(t, want, common.SortedKeys(m.Elements()), attribute)
		}
	}

	cluster := minimalClusterModel()
	cluster.Keeper = types.StringValue("keeper")
	withEntries := plan(
		map[string]GCPEnvClickHouseClusterModel{"ch": cluster},
		map[string]GCPEnvClickHouseKeeperModel{"keeper": {
			NodeType: types.StringValue("e2-standard-2"),
			Zones:    types.ListUnknown(types.StringType),
			Disk:     &GCPEnvClickHouseDiskModel{SizeGiB: types.Int64Value(10)},
		}},
	)

	created := resource.CreateResponse{State: tfsdk.State{Schema: schema.Schema, Raw: null}}
	r.Create(ctx, resource.CreateRequest{Plan: withEntries}, &created)
	require.Empty(t, created.Diagnostics)
	require.Contains(t, sent, `"clickHouseClusters":[{`)
	require.Contains(t, sent, `"clickHouseKeepers":[{`)
	requireOwned(created.State, []string{"ch"}, []string{"keeper"})

	read := resource.ReadResponse{State: created.State}
	newPrivateState(&read.Private)
	r.Read(ctx, resource.ReadRequest{State: created.State, Private: read.Private}, &read)
	require.Empty(t, read.Diagnostics)
	requireOwned(read.State, []string{"ch"}, []string{"keeper"})

	updated := resource.UpdateResponse{State: read.State}
	newPrivateState(&updated.Private)
	emptied := plan(map[string]GCPEnvClickHouseClusterModel{}, map[string]GCPEnvClickHouseKeeperModel{})
	r.Update(ctx, resource.UpdateRequest{Plan: emptied, State: read.State, Private: updated.Private}, &updated)
	require.False(t, updated.Diagnostics.HasError(), updated.Diagnostics)
	require.Contains(t, sent, `"clickHouseClustersPatch":{"delete":["ch"]}`)
	require.Contains(t, sent, `"clickHouseKeepersPatch":{"delete":["keeper"]}`)
	requireOwned(updated.State, nil, nil)

	imported := resource.ImportStateResponse{State: tfsdk.State{Schema: schema.Schema, Raw: null}}
	newPrivateState(&imported.Private)
	r.ImportState(ctx, resource.ImportStateRequest{ID: "env:clusters=ch;keepers=keeper"}, &imported)
	require.Empty(t, imported.Diagnostics)
	read = resource.ReadResponse{State: imported.State, Private: imported.Private}
	r.Read(ctx, resource.ReadRequest{State: imported.State, Private: imported.Private}, &read)
	require.Empty(t, read.Diagnostics)
	requireOwned(read.State, []string{"ch"}, []string{"keeper"})
}
