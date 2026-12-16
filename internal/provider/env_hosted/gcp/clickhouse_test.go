package hosted_env

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	common "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/common"
	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func ptr[T any](v T) *T { return &v }

func minimalClusterModel() GCPEnvHostedClickHouseClusterModel {
	return GCPEnvHostedClickHouseClusterModel{
		Image:    types.StringUnknown(),
		NodeType: types.StringValue("n2d-standard-2"),
		Zones:    types.ListUnknown(types.StringType),
		Shards:   types.Int64Value(1),
		Replicas: types.Int64Value(1),
		Stopped:  types.BoolValue(false),
		Keeper:   types.StringNull(),
		Disk:     &GCPEnvHostedClickHouseDiskModel{SizeGiB: types.Int64Value(100)},
	}
}

func minimalClusterSpec(name string) *sdk.GCPEnvHostedSpecFragment_ClickHouseClusters {
	return &sdk.GCPEnvHostedSpecFragment_ClickHouseClusters{
		Name:        name,
		Image:       "altinity/clickhouse-server:25.8",
		MachineType: "n2d-standard-2",
		Zones:       []string{"us-west1-a"},
		Shards:      1,
		Replicas:    1,
		Disk:        sdk.GCPEnvHostedSpecFragment_ClickHouseClusters_Disk{SizeInGiB: 100},
	}
}

func TestClickHouseClustersToSDK(t *testing.T) {
	cluster := minimalClusterModel()
	cluster.Keeper = types.StringValue("keeper")
	cluster.ExtraDisks = map[string]GCPEnvHostedClickHouseDiskModel{"disk2": {SizeGiB: types.Int64Value(50)}}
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

	got, diags := clickHouseClustersToSDK(context.Background(), map[string]GCPEnvHostedClickHouseClusterModel{"ch": cluster})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}

	want := []*sdk.GCPEnvHostedClickHouseClusterSpecInput{{
		Name:        "ch",
		MachineType: "n2d-standard-2",
		Shards:      ptr(int64(1)),
		Replicas:    ptr(int64(1)),
		Stopped:     ptr(false),
		Keeper:      ptr("keeper"),
		Disk:        &sdk.GCPEnvHostedClickHouseClusterDiskSpecInput{SizeInGiB: 100},
		ExtraDisks:  []*sdk.GCPEnvHostedClickHouseNamedDiskSpecInput{{Name: "disk2", SizeInGiB: 50}},
		Users: []*sdk.GCPEnvHostedClickHouseUserSpecInput{{
			Name:      "app",
			Profile:   ptr("readonly"),
			Databases: []*sdk.GCPEnvHostedClickHouseUserDatabaseSpecInput{{Name: "db"}},
			Password:  &sdk.GCPEnvHostedClickHouseUserPasswordSpecInput{Type: sdk.GCPEnvHostedClickHouseUserPasswordTypeSha256Hex, EncValue: ptr("enc")},
		}},
		Profiles: []*sdk.GCPEnvHostedClickHouseProfileSpecInput{{
			Name:     "readonly",
			Settings: []*sdk.GCPEnvHostedClickHouseProfileSettingSpecInput{{Key: "max_threads", Value: ptr("2")}, {Key: "readonly", Value: ptr("1")}},
		}},
		ServerSettings: []*sdk.GCPEnvHostedClickHouseServerSettingSpecInput{{Key: "max_connections", Value: ptr("100")}},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("unexpected input:\n got %#v\nwant %#v", got[0], want[0])
	}
}

func TestClickHouseKeepersToSDK(t *testing.T) {
	got, diags := clickHouseKeepersToSDK(context.Background(), map[string]GCPEnvHostedClickHouseKeeperModel{"keeper": {
		NodeType: types.StringValue("e2-standard-2"),
		Zones:    stringList("us-west1-a"),
		Replicas: types.Int64Value(3),
		Stopped:  types.BoolUnknown(),
		Disk:     &GCPEnvHostedClickHouseDiskModel{SizeGiB: types.Int64Value(10)},
	}})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}

	want := []*sdk.GCPEnvHostedClickHouseKeeperSpecInput{{
		Name:        "keeper",
		MachineType: "e2-standard-2",
		Zones:       []string{"us-west1-a"},
		Replicas:    ptr(int64(3)),
		Disk:        &sdk.GCPEnvHostedClickHouseKeeperDiskSpecInput{SizeInGiB: 10},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("unexpected input:\n got %#v\nwant %#v", got[0], want[0])
	}
}

func TestClickHouseToModelKeepsOnlyOwnedEntriesAndEchoesNulls(t *testing.T) {
	prior := map[string]GCPEnvHostedClickHouseClusterModel{"ch": minimalClusterModel()}
	console := minimalClusterSpec("console-ch")
	owned := minimalClusterSpec("ch")
	owned.Users = []*sdk.GCPEnvHostedSpecFragment_ClickHouseClusters_Users{{Name: "default"}}

	got, diags := clickHouseClustersToModel(prior, []*sdk.GCPEnvHostedSpecFragment_ClickHouseClusters{console, owned})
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
	got, _ = clickHouseClustersToModel(map[string]GCPEnvHostedClickHouseClusterModel{"ch": emptyUsers}, []*sdk.GCPEnvHostedSpecFragment_ClickHouseClusters{owned})
	if users := got["ch"].Users; users == nil || len(users) != 0 {
		t.Errorf("an empty users map must stay empty, not null, got %#v", users)
	}

	if got, _ := clickHouseClustersToModel(nil, []*sdk.GCPEnvHostedSpecFragment_ClickHouseClusters{console}); got != nil {
		t.Errorf("an omitted clickhouse_clusters must stay null, got %#v", got)
	}
	if got := clickHouseKeepersToModel(nil, []*sdk.GCPEnvHostedSpecFragment_ClickHouseKeepers{{Name: "console-keeper"}}); got != nil {
		t.Errorf("an omitted clickhouse_keepers must stay null, got %#v", got)
	}
}

func TestClickHouseDataSourceModelReportsEverythingWithEmptyCollections(t *testing.T) {
	clusters, diags := clickHouseClustersToDataSourceModel([]*sdk.GCPEnvHostedSpecFragment_ClickHouseClusters{minimalClusterSpec("console-ch")})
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

func TestApplySpecLeavesOmittedClickHouseNull(t *testing.T) {
	model := minimalModel()
	spec := minimalSpec()
	spec.ClickHouseClusters = []*sdk.GCPEnvHostedSpecFragment_ClickHouseClusters{minimalClusterSpec("console-ch")}

	if diags := model.applySpec(context.Background(), "dummy-env", spec, 1); diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if model.ClickHouseClusters != nil || model.ClickHouseKeepers != nil {
		t.Errorf("omitted ClickHouse maps must stay null, got %#v / %#v", model.ClickHouseClusters, model.ClickHouseKeepers)
	}
}

func TestUpdatePatchesOnlyWhatTerraformChanges(t *testing.T) {
	keeper := GCPEnvHostedClickHouseKeeperModel{
		NodeType: types.StringValue("e2-standard-2"),
		Replicas: types.Int64Value(1),
		Disk:     &GCPEnvHostedClickHouseDiskModel{SizeGiB: types.Int64Value(10)},
	}
	prior := minimalModel()
	prior.ClickHouseClusters = map[string]GCPEnvHostedClickHouseClusterModel{"same": minimalClusterModel(), "grown": minimalClusterModel(), "dropped": minimalClusterModel()}
	prior.ClickHouseKeepers = map[string]GCPEnvHostedClickHouseKeeperModel{"keeper": keeper, "old-keeper": keeper}

	grown := minimalClusterModel()
	grown.Disk = &GCPEnvHostedClickHouseDiskModel{SizeGiB: types.Int64Value(200)}
	planned := minimalModel()
	planned.ClickHouseClusters = map[string]GCPEnvHostedClickHouseClusterModel{"same": minimalClusterModel(), "grown": grown}
	planned.ClickHouseKeepers = map[string]GCPEnvHostedClickHouseKeeperModel{"keeper": keeper}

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

func TestGCPHostedModifyPlanRefusesClickHouseDataLoss(t *testing.T) {
	ctx := context.Background()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("expected no env read when no names change")
	}))
	t.Cleanup(srv.Close)
	res := newGCPHostedResource(sdk.NewClient(srv.Client(), srv.URL, nil))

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

func TestGCPHostedUpdateRefusesStaleEnv(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":{"gcpEnvHosted":{"name":"env","specRevision":200,"spec":{"clickHouseClusters":[{"name":"ch"}]}}}}`)
	}))
	t.Cleanup(srv.Close)
	r := newGCPHostedResource(sdk.NewClient(srv.Client(), srv.URL, nil))

	clusters := map[string]GCPEnvHostedClickHouseClusterModel{"ch": minimalClusterModel()}
	validate := func(priorRevision int64) diag.Diagnostics {
		return common.ValidateClickHouseUpdate(context.Background(), "env", types.BoolValue(false), types.Int64Value(priorRevision), true,
			clusters, clusters, map[string]GCPEnvHostedClickHouseKeeperModel(nil), nil, r.readEnvClickHouse)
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

	input, diags := clickHouseClustersToSDK(ctx, map[string]GCPEnvHostedClickHouseClusterModel{"ch": cluster})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if input[0].Backup == nil || input[0].Backup.Enabled {
		t.Errorf("expected backups disabled to be sent, got %#v", input[0].Backup)
	}

	cluster.Backup = &common.ClickHouseBackupModel{Enabled: types.BoolUnknown()}
	if input, _ := clickHouseClustersToSDK(ctx, map[string]GCPEnvHostedClickHouseClusterModel{"ch": cluster}); input[0].Backup != nil {
		t.Errorf("an unknown backup must not be sent, got %#v", input[0].Backup)
	}

	spec := minimalClusterSpec("ch")
	spec.Backup.Enabled = true
	if got := clickHouseClusterToModel(GCPEnvHostedClickHouseClusterModel{}, spec); got.Backup == nil || !got.Backup.Enabled.ValueBool() {
		t.Errorf("expected backups read as enabled, got %#v", got.Backup)
	}
}

func TestClickHouseConnectionRoundTrip(t *testing.T) {
	cluster := minimalClusterModel()
	cluster.Connection = common.ClickHouseConnectionToModel([]string{"203.0.113.0/24"}, false, true)

	input, diags := clickHouseClustersToSDK(context.Background(), map[string]GCPEnvHostedClickHouseClusterModel{"ch": cluster})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	c := input[0].Connection
	if c == nil || !reflect.DeepEqual(c.SourceIPRanges.Value(), []string{"203.0.113.0/24"}) || c.PublicEndpointEnabled == nil || *c.PublicEndpointEnabled || c.ZoneAwarenessEnabled == nil || !*c.ZoneAwarenessEnabled {
		t.Errorf("unexpected connection sent: %#v", c)
	}

	spec := minimalClusterSpec("ch")
	spec.Connection = sdk.GCPEnvHostedSpecFragment_ClickHouseClusters_Connection{SourceIPRanges: []string{"198.51.100.7"}, PublicEndpointEnabled: true, ZoneAwarenessEnabled: false}
	got := clickHouseClusterToModel(GCPEnvHostedClickHouseClusterModel{}, spec)
	if want := common.ClickHouseConnectionToModel([]string{"198.51.100.7"}, true, false); got.Connection == nil || !reflect.DeepEqual(*got.Connection, *want) {
		t.Errorf("unexpected connection read: %#v", got.Connection)
	}
}
