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

func minimalClusterModel() AWSEnvHostedClickHouseClusterModel {
	return AWSEnvHostedClickHouseClusterModel{
		Image:    types.StringUnknown(),
		NodeType: types.StringValue("m6i.large"),
		ZoneIDs:  types.ListUnknown(types.StringType),
		Shards:   types.Int64Value(1),
		Replicas: types.Int64Value(1),
		Stopped:  types.BoolValue(false),
		Keeper:   types.StringNull(),
		Disk:     &AWSEnvHostedClickHouseDiskModel{SizeGiB: types.Int64Value(100), Iops: types.Int64Null(), ThroughputMiBs: types.Int64Null()},
	}
}

func minimalClusterSpec(name string) *sdk.AWSEnvHostedSpecFragment_ClickHouseClusters {
	return &sdk.AWSEnvHostedSpecFragment_ClickHouseClusters{
		Name:         name,
		Image:        "altinity/clickhouse-server:25.8",
		InstanceType: "m6i.large",
		ZoneIDs:      []string{"use1-az1"},
		Shards:       1,
		Replicas:     1,
		Disk:         sdk.AWSEnvHostedSpecFragment_ClickHouseClusters_Disk{SizeInGiB: 100},
	}
}

func TestClickHouseClustersToSDK(t *testing.T) {
	cluster := minimalClusterModel()
	cluster.Keeper = types.StringValue("keeper")
	cluster.ExtraDisks = map[string]AWSEnvHostedClickHouseDiskModel{"disk2": {SizeGiB: types.Int64Value(50)}}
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

	got, diags := clickHouseClustersToSDK(context.Background(), map[string]AWSEnvHostedClickHouseClusterModel{"ch": cluster})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}

	want := []*sdk.AWSEnvHostedClickHouseClusterSpecInput{{
		Name:         "ch",
		InstanceType: "m6i.large",
		Shards:       ptr(int64(1)),
		Replicas:     ptr(int64(1)),
		Stopped:      ptr(false),
		Keeper:       ptr("keeper"),
		Disk:         &sdk.AWSEnvHostedClickHouseClusterDiskSpecInput{SizeInGiB: 100},
		ExtraDisks:   []*sdk.AWSEnvHostedClickHouseNamedDiskSpecInput{{Name: "disk2", SizeInGiB: 50}},
		Users: []*sdk.AWSEnvHostedClickHouseUserSpecInput{{
			Name:      "app",
			Profile:   ptr("readonly"),
			Databases: []*sdk.AWSEnvHostedClickHouseUserDatabaseSpecInput{{Name: "db"}},
			Password:  &sdk.AWSEnvHostedClickHouseUserPasswordSpecInput{Type: sdk.AWSEnvHostedClickHouseUserPasswordTypeSha256Hex, EncValue: ptr("enc")},
		}},
		Profiles: []*sdk.AWSEnvHostedClickHouseProfileSpecInput{{
			Name:     "readonly",
			Settings: []*sdk.AWSEnvHostedClickHouseProfileSettingSpecInput{{Key: "max_threads", Value: ptr("2")}, {Key: "readonly", Value: ptr("1")}},
		}},
		ServerSettings: []*sdk.AWSEnvHostedClickHouseServerSettingSpecInput{{Key: "max_connections", Value: ptr("100")}},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("unexpected input:\n got %#v\nwant %#v", got[0], want[0])
	}
}

func TestClickHouseKeepersToSDK(t *testing.T) {
	got, diags := clickHouseKeepersToSDK(context.Background(), map[string]AWSEnvHostedClickHouseKeeperModel{"keeper": {
		NodeType: types.StringValue("t4g.large"),
		ZoneIDs:  stringList("use1-az1"),
		Replicas: types.Int64Value(3),
		Stopped:  types.BoolUnknown(),
		Disk:     &AWSEnvHostedClickHouseDiskModel{SizeGiB: types.Int64Value(10)},
	}})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}

	want := []*sdk.AWSEnvHostedClickHouseKeeperSpecInput{{
		Name:         "keeper",
		InstanceType: "t4g.large",
		ZoneIDs:      []string{"use1-az1"},
		Replicas:     ptr(int64(3)),
		Disk:         &sdk.AWSEnvHostedClickHouseKeeperDiskSpecInput{SizeInGiB: 10},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("unexpected input:\n got %#v\nwant %#v", got[0], want[0])
	}
}

func TestClickHouseToModelKeepsOnlyOwnedEntriesAndEchoesNulls(t *testing.T) {
	prior := map[string]AWSEnvHostedClickHouseClusterModel{"ch": minimalClusterModel()}
	console := minimalClusterSpec("console-ch")
	owned := minimalClusterSpec("ch")
	owned.Users = []*sdk.AWSEnvHostedSpecFragment_ClickHouseClusters_Users{{Name: "default"}}

	got, diags := clickHouseClustersToModel(prior, []*sdk.AWSEnvHostedSpecFragment_ClickHouseClusters{console, owned})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if len(got) != 1 {
		t.Fatalf("expected only the owned cluster, got %v", got)
	}

	ch := got["ch"]
	if ch.NodeType.ValueString() != "m6i.large" || ch.Disk.SizeGiB.ValueInt64() != 100 || ch.Image.ValueString() != "altinity/clickhouse-server:25.8" {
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
	got, _ = clickHouseClustersToModel(map[string]AWSEnvHostedClickHouseClusterModel{"ch": emptyUsers}, []*sdk.AWSEnvHostedSpecFragment_ClickHouseClusters{owned})
	if users := got["ch"].Users; users == nil || len(users) != 0 {
		t.Errorf("an empty users map must stay empty, not null, got %#v", users)
	}

	if got, _ := clickHouseClustersToModel(nil, []*sdk.AWSEnvHostedSpecFragment_ClickHouseClusters{console}); got != nil {
		t.Errorf("an omitted clickhouse_clusters must stay null, got %#v", got)
	}
	if got := clickHouseKeepersToModel(nil, []*sdk.AWSEnvHostedSpecFragment_ClickHouseKeepers{{Name: "console-keeper"}}); got != nil {
		t.Errorf("an omitted clickhouse_keepers must stay null, got %#v", got)
	}
}

func TestClickHouseDataSourceModelReportsEverythingWithEmptyCollections(t *testing.T) {
	clusters, diags := clickHouseClustersToDataSourceModel([]*sdk.AWSEnvHostedSpecFragment_ClickHouseClusters{minimalClusterSpec("console-ch")})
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
	spec.ClickHouseClusters = []*sdk.AWSEnvHostedSpecFragment_ClickHouseClusters{minimalClusterSpec("console-ch")}

	if diags := model.applySpec(context.Background(), "dummy-env", spec, 1); diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if model.ClickHouseClusters != nil || model.ClickHouseKeepers != nil {
		t.Errorf("omitted ClickHouse maps must stay null, got %#v / %#v", model.ClickHouseClusters, model.ClickHouseKeepers)
	}
}

func TestUpdatePatchesOnlyWhatTerraformChanges(t *testing.T) {
	keeper := AWSEnvHostedClickHouseKeeperModel{
		NodeType: types.StringValue("t4g.large"),
		Replicas: types.Int64Value(1),
		Disk:     &AWSEnvHostedClickHouseDiskModel{SizeGiB: types.Int64Value(10)},
	}
	prior := minimalModel()
	prior.ClickHouseClusters = map[string]AWSEnvHostedClickHouseClusterModel{"same": minimalClusterModel(), "grown": minimalClusterModel(), "dropped": minimalClusterModel()}
	prior.ClickHouseKeepers = map[string]AWSEnvHostedClickHouseKeeperModel{"keeper": keeper, "old-keeper": keeper}

	grown := minimalClusterModel()
	grown.Disk = &AWSEnvHostedClickHouseDiskModel{SizeGiB: types.Int64Value(200)}
	planned := minimalModel()
	planned.ClickHouseClusters = map[string]AWSEnvHostedClickHouseClusterModel{"same": minimalClusterModel(), "grown": grown}
	planned.ClickHouseKeepers = map[string]AWSEnvHostedClickHouseKeeperModel{"keeper": keeper}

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

func TestAWSHostedModifyPlanRefusesClickHouseDataLoss(t *testing.T) {
	ctx := context.Background()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("expected no env read when no names change")
	}))
	t.Cleanup(srv.Close)
	res := newAWSHostedResource(sdk.NewClient(srv.Client(), srv.URL, nil))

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

func TestAWSHostedUpdateRefusesStaleEnv(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":{"awsEnvHosted":{"name":"env","specRevision":200,"spec":{"clickHouseClusters":[{"name":"ch"}]}}}}`)
	}))
	t.Cleanup(srv.Close)
	r := newAWSHostedResource(sdk.NewClient(srv.Client(), srv.URL, nil))

	clusters := map[string]AWSEnvHostedClickHouseClusterModel{"ch": minimalClusterModel()}
	validate := func(priorRevision int64) diag.Diagnostics {
		return common.ValidateClickHouseUpdate(context.Background(), "env", types.BoolValue(false), types.Int64Value(priorRevision), true,
			clusters, clusters, map[string]AWSEnvHostedClickHouseKeeperModel(nil), nil, r.readEnvClickHouse)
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

	input, diags := clickHouseClustersToSDK(ctx, map[string]AWSEnvHostedClickHouseClusterModel{"ch": cluster})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if input[0].Backup == nil || input[0].Backup.Enabled {
		t.Errorf("expected backups disabled to be sent, got %#v", input[0].Backup)
	}

	cluster.Backup = &common.ClickHouseBackupModel{Enabled: types.BoolUnknown()}
	if input, _ := clickHouseClustersToSDK(ctx, map[string]AWSEnvHostedClickHouseClusterModel{"ch": cluster}); input[0].Backup != nil {
		t.Errorf("an unknown backup must not be sent, got %#v", input[0].Backup)
	}

	spec := minimalClusterSpec("ch")
	spec.Backup.Enabled = true
	if got := clickHouseClusterToModel(AWSEnvHostedClickHouseClusterModel{}, spec); got.Backup == nil || !got.Backup.Enabled.ValueBool() {
		t.Errorf("expected backups read as enabled, got %#v", got.Backup)
	}
}

func TestClickHouseZoneIDsAndDiskTuningRoundTrip(t *testing.T) {
	ctx := context.Background()
	cluster := minimalClusterModel()
	cluster.ZoneIDs = stringList("use1-az2", "use1-az1")
	cluster.Disk = &AWSEnvHostedClickHouseDiskModel{SizeGiB: types.Int64Value(100), Iops: types.Int64Value(4000), ThroughputMiBs: types.Int64Null()}
	cluster.ExtraDisks = map[string]AWSEnvHostedClickHouseDiskModel{"disk1": {SizeGiB: types.Int64Value(50), ThroughputMiBs: types.Int64Value(250)}}

	input, diags := clickHouseClustersToSDK(ctx, map[string]AWSEnvHostedClickHouseClusterModel{"ch": cluster})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if !reflect.DeepEqual(input[0].ZoneIDs, []string{"use1-az2", "use1-az1"}) {
		t.Errorf("expected zone IDs sent as configured, got %v", input[0].ZoneIDs)
	}
	if want := (&sdk.AWSEnvHostedClickHouseClusterDiskSpecInput{SizeInGiB: 100, Iops: ptr(int64(4000))}); !reflect.DeepEqual(input[0].Disk, want) {
		t.Errorf("unexpected disk input: %#v", input[0].Disk)
	}
	if want := []*sdk.AWSEnvHostedClickHouseNamedDiskSpecInput{{Name: "disk1", SizeInGiB: 50, ThroughputInMiBps: ptr(int64(250))}}; !reflect.DeepEqual(input[0].ExtraDisks, want) {
		t.Errorf("unexpected extra disks input: %#v", input[0].ExtraDisks[0])
	}

	spec := minimalClusterSpec("ch")
	spec.ZoneIDs = []string{"use1-az1", "use1-az2"}
	spec.Disk = sdk.AWSEnvHostedSpecFragment_ClickHouseClusters_Disk{SizeInGiB: 100, Iops: 4000, ThroughputInMiBps: 0}
	got := clickHouseClusterToModel(cluster, spec)
	if first := firstString(t, got.ZoneIDs); first != "use1-az2" {
		t.Errorf("expected zone IDs kept in config order, got %v", got.ZoneIDs)
	}
	if got.Disk.Iops.ValueInt64() != 4000 || !got.Disk.ThroughputMiBs.IsNull() {
		t.Errorf("expected iops read back and an unset throughput null, got %#v", got.Disk)
	}

	keeper := clickHouseKeeperToModel(AWSEnvHostedClickHouseKeeperModel{}, &sdk.AWSEnvHostedSpecFragment_ClickHouseKeepers{
		Name: "keeper", InstanceType: "t4g.large", ZoneIDs: []string{"use1-az1"}, Replicas: 1,
		Disk: sdk.AWSEnvHostedSpecFragment_ClickHouseKeepers_Disk{SizeInGiB: 10, ThroughputInMiBps: 125},
	})
	if keeper.NodeType.ValueString() != "t4g.large" || firstString(t, keeper.ZoneIDs) != "use1-az1" || keeper.Disk.ThroughputMiBs.ValueInt64() != 125 || !keeper.Disk.Iops.IsNull() {
		t.Errorf("unexpected keeper: %#v", keeper)
	}
}

func TestClickHouseConnectionRoundTrip(t *testing.T) {
	cluster := minimalClusterModel()
	cluster.Connection = common.ClickHouseConnectionToModel([]string{"203.0.113.0/24"}, false, true)

	input, diags := clickHouseClustersToSDK(context.Background(), map[string]AWSEnvHostedClickHouseClusterModel{"ch": cluster})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	c := input[0].Connection
	if c == nil || !reflect.DeepEqual(c.SourceIPRanges.Value(), []string{"203.0.113.0/24"}) || c.PublicEndpointEnabled == nil || *c.PublicEndpointEnabled || c.ZoneAwarenessEnabled == nil || !*c.ZoneAwarenessEnabled {
		t.Errorf("unexpected connection sent: %#v", c)
	}

	spec := minimalClusterSpec("ch")
	spec.Connection = sdk.AWSEnvHostedSpecFragment_ClickHouseClusters_Connection{SourceIPRanges: []string{"198.51.100.7"}, PublicEndpointEnabled: true, ZoneAwarenessEnabled: false}
	got := clickHouseClusterToModel(AWSEnvHostedClickHouseClusterModel{}, spec)
	if want := common.ClickHouseConnectionToModel([]string{"198.51.100.7"}, true, false); got.Connection == nil || !reflect.DeepEqual(*got.Connection, *want) {
		t.Errorf("unexpected connection read: %#v", got.Connection)
	}
}
