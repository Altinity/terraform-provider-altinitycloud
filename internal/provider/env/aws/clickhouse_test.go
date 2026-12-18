package env

import (
	"context"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/99designs/gqlgen/graphql"
	common "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/common"
	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"
)

func chList(t *testing.T, values ...string) types.List {
	t.Helper()
	elements := make([]attr.Value, 0, len(values))
	for _, v := range values {
		elements = append(elements, types.StringValue(v))
	}
	list, diags := types.ListValue(types.StringType, elements)
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	return list
}

func minimalClusterModel() AWSEnvClickHouseClusterModel {
	return AWSEnvClickHouseClusterModel{
		Image:    types.StringNull(),
		NodeType: types.StringValue("m6i.large"),
		Zones:    types.ListNull(types.StringType),
		Shards:   types.Int64Null(),
		Replicas: types.Int64Null(),
		Stopped:  types.BoolValue(false),
		Keeper:   types.StringValue("keeper"),
		Disk:     &AWSEnvClickHouseClusterDiskModel{SizeGiB: types.Int64Value(100)},
	}
}

func TestClickHouseClustersToSDK(t *testing.T) {
	ctx := context.Background()

	t.Run("no clusters returns nil", func(t *testing.T) {
		got, diags := clickHouseClustersToSDK(ctx, nil)
		if diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}
		if got != nil {
			t.Errorf("expected nil, got %#v", got)
		}
	})

	t.Run("omitted optionals stay nil", func(t *testing.T) {
		got, diags := clickHouseClustersToSDK(ctx, map[string]AWSEnvClickHouseClusterModel{"ch": minimalClusterModel()})
		if diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}

		c := got[0]
		if c.Image != nil || c.Shards != nil || c.Replicas != nil || c.Zones != nil {
			t.Errorf("omitted optionals must stay nil, got %#v", c)
		}
		if c.ExtraDisks != nil || c.Users != nil || c.Profiles != nil || c.Quotas != nil || c.ServerSettings != nil {
			t.Errorf("omitted collections must stay nil, got %#v", c)
		}
		if c.Disk.Iops != nil || c.Disk.ThroughputInMiBps != nil {
			t.Errorf("omitted disk attributes must stay nil, got %#v", c.Disk)
		}
	})

	t.Run("unknown attributes are omitted, never sent as empty values", func(t *testing.T) {
		model := minimalClusterModel()
		model.Image = types.StringUnknown()
		model.Keeper = types.StringUnknown()
		model.Zones = types.ListUnknown(types.StringType)
		model.Disk = &AWSEnvClickHouseClusterDiskModel{
			SizeGiB:        types.Int64Value(100),
			Iops:           types.Int64Unknown(),
			ThroughputMiBs: types.Int64Unknown(),
		}

		got, diags := clickHouseClustersToSDK(ctx, map[string]AWSEnvClickHouseClusterModel{"ch": model})
		if diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}

		c := got[0]
		if c.Image != nil || c.Keeper != nil || c.Zones != nil {
			t.Errorf("unknown attributes must be omitted, got %#v", c)
		}
		if c.Disk.Iops != nil || c.Disk.ThroughputInMiBps != nil {
			t.Errorf("unknown disk attributes must be omitted, got %#v", c.Disk)
		}
	})

	t.Run("every field round trips", func(t *testing.T) {
		model := minimalClusterModel()
		model.Image = types.StringValue("altinity/clickhouse-server:25.8")
		model.Zones = chList(t, "us-east-1a", "us-east-1b")
		model.Shards = types.Int64Value(2)
		model.Replicas = types.Int64Value(3)
		model.Disk = &AWSEnvClickHouseClusterDiskModel{
			SizeGiB:        types.Int64Value(500),
			Iops:           types.Int64Value(3000),
			ThroughputMiBs: types.Int64Value(125),
		}
		model.ExtraDisks = map[string]AWSEnvClickHouseNamedDiskModel{"disk1": {
			SizeGiB: types.Int64Value(50),
		}}
		model.ServerSettings = map[string]types.String{
			"max_concurrent_queries": types.StringValue("200"),
			"logger/level":           types.StringValue("debug"),
		}
		model.Profiles = map[string]common.ClickHouseProfileModel{"readonly": {
			Settings: map[string]types.String{"readonly": types.StringValue("1")},
		}}
		model.Quotas = map[string]common.ClickHouseQuotaModel{"q": {
			KeyedBy: types.StringValue("IP_ADDRESS"),
			Intervals: []common.ClickHouseQuotaIntervalModel{{
				DurationSeconds: types.Int64Value(3600),
				Queries:         types.Int64Value(1000),
				ReadRows:        types.Int64Null(),
			}},
		}}
		model.Users = map[string]common.ClickHouseUserModel{"app": {
			Profile:   types.StringValue("readonly"),
			Databases: chList(t, "analytics"),
			Grants:    chList(t, "SELECT ON analytics.*"),
			Password: &common.ClickHouseUserPasswordModel{
				Type:     types.StringValue("SHA256_HEX"),
				EncValue: types.StringValue("deadbeef"),
			},
		}}

		got, diags := clickHouseClustersToSDK(ctx, map[string]AWSEnvClickHouseClusterModel{"ch": model})
		if diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}

		c := got[0]
		if len(c.Zones) != 2 || *c.Shards != 2 || *c.Replicas != 3 {
			t.Errorf("unexpected topology: %#v", c)
		}
		if c.Disk.SizeInGiB != 500 || *c.Disk.Iops != 3000 || *c.Disk.ThroughputInMiBps != 125 {
			t.Errorf("unexpected disk: %#v", c.Disk)
		}
		if len(c.ExtraDisks) != 1 || c.ExtraDisks[0].Name != "disk1" || c.ExtraDisks[0].SizeInGiB != 50 {
			t.Errorf("unexpected extra disks: %#v", c.ExtraDisks)
		}
		if len(c.ServerSettings) != 2 || c.ServerSettings[0].Key != "logger/level" || c.ServerSettings[1].Key != "max_concurrent_queries" || *c.ServerSettings[1].Value != "200" {
			t.Errorf("expected server settings sorted by name, got %#v", c.ServerSettings)
		}
		if len(c.Profiles) != 1 || len(c.Profiles[0].Settings) != 1 || c.Profiles[0].Settings[0].Key != "readonly" || *c.Profiles[0].Settings[0].Value != "1" {
			t.Errorf("unexpected profiles: %#v", c.Profiles)
		}

		q := c.Quotas[0]
		if *q.KeyedBy != sdk.ClickHouseQuotaKeyedByIPAddress {
			t.Errorf("keyed_by = %v, want IP_ADDRESS", *q.KeyedBy)
		}
		if q.Intervals[0].Duration != 3600 || *q.Intervals[0].Queries != 1000 {
			t.Errorf("unexpected interval: %#v", q.Intervals[0])
		}
		if q.Intervals[0].ReadRows != nil {
			t.Errorf("an unset limit must stay nil, got %v", *q.Intervals[0].ReadRows)
		}

		u := c.Users[0]
		if u.Password.Type != sdk.AWSEnvClickHouseUserPasswordTypeSha256Hex || *u.Password.EncValue != "deadbeef" {
			t.Errorf("unexpected password: %#v", u.Password)
		}
		if len(u.Databases) != 1 || u.Databases[0].Name != "analytics" {
			t.Errorf("unexpected user scoping: %#v", u)
		}
		if len(u.Grants) != 1 {
			t.Errorf("unexpected grants: %v", u.Grants)
		}
	})
}

func TestClickHouseKeepersToSDK(t *testing.T) {
	ctx := context.Background()

	t.Run("omitted optionals stay nil", func(t *testing.T) {
		got, diags := clickHouseKeepersToSDK(ctx, map[string]AWSEnvClickHouseKeeperModel{"keeper": {
			NodeType: types.StringValue("t4g.large"),
			Zones:    types.ListNull(types.StringType),
			Replicas: types.Int64Null(),
			Stopped:  types.BoolNull(),
			Disk:     &AWSEnvClickHouseKeeperDiskModel{SizeGiB: types.Int64Value(30)},
		}})
		if diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}

		k := got[0]
		if k.Zones != nil || k.Replicas != nil || k.Stopped != nil {
			t.Errorf("omitted optionals must stay nil, got %#v", k)
		}
		if k.Disk.SizeInGiB != 30 || k.Disk.Iops != nil {
			t.Errorf("unexpected disk: %#v", k.Disk)
		}
	})

	t.Run("every field round trips", func(t *testing.T) {
		got, diags := clickHouseKeepersToSDK(ctx, map[string]AWSEnvClickHouseKeeperModel{"keeper": {
			NodeType: types.StringValue("t4g.large"),
			Zones:    chList(t, "us-east-1a"),
			Replicas: types.Int64Value(3),
			Stopped:  types.BoolValue(true),
			Disk:     &AWSEnvClickHouseKeeperDiskModel{SizeGiB: types.Int64Value(30), Iops: types.Int64Value(3000)},
		}})
		if diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}

		k := got[0]
		if k.Name != "keeper" || *k.Replicas != 3 || !*k.Stopped || len(k.Zones) != 1 {
			t.Errorf("unexpected keeper: %#v", k)
		}
	})
}

func chStrings(t *testing.T, list types.List) []string {
	t.Helper()
	var values []string
	for _, e := range list.Elements() {
		v, ok := e.(types.String)
		if !ok {
			t.Fatalf("expected a string element, got %T", e)
		}
		values = append(values, v.ValueString())
	}
	return values
}

func chUser(name string) *sdk.AWSEnvSpecFragment_ClickHouseClusters_Users {
	return &sdk.AWSEnvSpecFragment_ClickHouseClusters_Users{
		Name:     name,
		Password: sdk.AWSEnvSpecFragment_ClickHouseClusters_Users_Password{Type: sdk.AWSEnvClickHouseUserPasswordTypeSha256Hex},
	}
}

func minimalClusterFragment(name string) *sdk.AWSEnvSpecFragment_ClickHouseClusters {
	return &sdk.AWSEnvSpecFragment_ClickHouseClusters{
		Name:         name,
		Image:        "altinity/clickhouse-server:25.8",
		InstanceType: "m6i.large",
		Zones:        []string{"us-east-1a"},
		Shards:       1,
		Replicas:     2,
		Keeper:       "keeper",
		Disk:         sdk.AWSEnvSpecFragment_ClickHouseClusters_Disk{SizeInGiB: 100, Iops: 3000, ThroughputInMiBps: 125},
	}
}

func chClustersToModel(t *testing.T, prior map[string]AWSEnvClickHouseClusterModel, clusters ...*sdk.AWSEnvSpecFragment_ClickHouseClusters) map[string]AWSEnvClickHouseClusterModel {
	t.Helper()
	got, diags := clickHouseClustersToModel(prior, clusters)
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	return got
}

func TestClickHouseClustersToModel(t *testing.T) {
	t.Run("only clusters prior state managed are kept", func(t *testing.T) {
		if got := chClustersToModel(t, nil, minimalClusterFragment("ch")); got != nil {
			t.Errorf("expected nil without prior state, got %#v", got)
		}

		prior := map[string]AWSEnvClickHouseClusterModel{"mine": {}}
		got := chClustersToModel(t, prior, nil, minimalClusterFragment("mine"), minimalClusterFragment("made-in-the-console"))
		if _, ok := got["mine"]; len(got) != 1 || !ok {
			t.Errorf("expected only the managed cluster, got %#v", got)
		}
	})

	t.Run("every field maps", func(t *testing.T) {
		fragment := minimalClusterFragment("ch")
		fragment.ExtraDisks = []*sdk.AWSEnvSpecFragment_ClickHouseClusters_ExtraDisks{{Name: "disk1", SizeInGiB: 50}}
		fragment.ServerSettings = []*sdk.AWSEnvSpecFragment_ClickHouseClusters_ServerSettings{{Key: "max_concurrent_queries", Value: "200"}}
		fragment.Profiles = []*sdk.AWSEnvSpecFragment_ClickHouseClusters_Profiles{{
			Name:     "readonly",
			Settings: []*sdk.AWSEnvSpecFragment_ClickHouseClusters_Profiles_Settings{{Key: "readonly", Value: "1"}},
		}}
		queries := uint64(1000)
		fragment.Quotas = []*sdk.ClickHouseQuotaSpecFragment{{
			Name:      "q",
			KeyedBy:   sdk.ClickHouseQuotaKeyedByIPAddress,
			Intervals: []*sdk.ClickHouseQuotaSpecFragment_Intervals{{Duration: 3600, Queries: &queries}},
		}}
		app := chUser("app")
		app.Profile = "readonly"
		app.Databases = []*sdk.AWSEnvSpecFragment_ClickHouseClusters_Users_Databases{{Name: "analytics"}}
		fragment.Users = []*sdk.AWSEnvSpecFragment_ClickHouseClusters_Users{app}

		c := chClustersToModel(t, map[string]AWSEnvClickHouseClusterModel{"ch": {}}, fragment)["ch"]
		if c.NodeType.ValueString() != "m6i.large" || c.Keeper.ValueString() != "keeper" || c.Replicas.ValueInt64() != 2 {
			t.Errorf("unexpected cluster: %#v", c)
		}
		if zones := chStrings(t, c.Zones); len(zones) != 1 || zones[0] != "us-east-1a" {
			t.Errorf("unexpected zones: %v", zones)
		}
		if c.Disk.SizeGiB.ValueInt64() != 100 || c.Disk.ThroughputMiBs.ValueInt64() != 125 {
			t.Errorf("unexpected disk: %#v", c.Disk)
		}
		if d := c.ExtraDisks["disk1"]; d.SizeGiB.ValueInt64() != 50 || !d.Iops.IsNull() {
			t.Errorf("unexpected extra disks: %#v", c.ExtraDisks)
		}
		if len(c.ServerSettings) != 1 || c.ServerSettings["max_concurrent_queries"].ValueString() != "200" {
			t.Errorf("unexpected server settings: %#v", c.ServerSettings)
		}
		if settings := c.Profiles["readonly"].Settings; len(settings) != 1 || settings["readonly"].ValueString() != "1" {
			t.Errorf("unexpected profiles: %#v", c.Profiles)
		}
		if q := c.Quotas["q"]; q.KeyedBy.ValueString() != "IP_ADDRESS" || q.Intervals[0].Queries.ValueInt64() != 1000 {
			t.Errorf("unexpected quotas: %#v", c.Quotas)
		}
		u := c.Users["app"]
		if u.Password.Type.ValueString() != "SHA256_HEX" || u.Profile.ValueString() != "readonly" {
			t.Errorf("unexpected user: %#v", u)
		}
		if dbs := chStrings(t, u.Databases); len(dbs) != 1 || dbs[0] != "analytics" {
			t.Errorf("unexpected databases: %v", dbs)
		}
	})

	t.Run("computed values come back from the API", func(t *testing.T) {
		// What a create plans: the key is known, every Optional+Computed value is not.
		planned := map[string]AWSEnvClickHouseClusterModel{"ch": {
			Image:    types.StringUnknown(),
			NodeType: types.StringValue("m6i.large"),
			Zones:    types.ListUnknown(types.StringType),
			Shards:   types.Int64Unknown(),
			Replicas: types.Int64Unknown(),
			Keeper:   types.StringUnknown(),
		}}

		c := chClustersToModel(t, planned, minimalClusterFragment("ch"))["ch"]
		if c.Image.IsUnknown() || c.Shards.IsUnknown() || c.Replicas.IsUnknown() || c.Keeper.IsUnknown() || c.Zones.IsUnknown() {
			t.Errorf("an unknown left in state fails the post-apply check: %#v", c)
		}
		if c.Image.ValueString() != "altinity/clickhouse-server:25.8" || c.Shards.ValueInt64() != 1 {
			t.Errorf("unexpected resolved values: %#v", c)
		}
		if c.Disk.Iops.ValueInt64() != 3000 || c.Disk.ThroughputMiBs.ValueInt64() != 125 {
			t.Errorf("disk defaults must come back from the API: %#v", c.Disk)
		}
	})

	t.Run("empty API echoes mirror the plan", func(t *testing.T) {
		// JSON [] unmarshals to a non-nil empty slice; it must read back as whatever the plan held.
		fragment := minimalClusterFragment("ch")
		fragment.ExtraDisks = []*sdk.AWSEnvSpecFragment_ClickHouseClusters_ExtraDisks{}
		fragment.ServerSettings = []*sdk.AWSEnvSpecFragment_ClickHouseClusters_ServerSettings{}
		fragment.Profiles = []*sdk.AWSEnvSpecFragment_ClickHouseClusters_Profiles{}
		fragment.Quotas = []*sdk.ClickHouseQuotaSpecFragment{}
		fragment.Users = []*sdk.AWSEnvSpecFragment_ClickHouseClusters_Users{chUser("grafana"), chUser("datadog")}

		omitted := chClustersToModel(t, map[string]AWSEnvClickHouseClusterModel{"ch": {}}, fragment)["ch"]
		if omitted.ExtraDisks != nil || omitted.ServerSettings != nil || omitted.Users != nil || omitted.Profiles != nil || omitted.Quotas != nil {
			t.Errorf("omitted collections must stay nil, got %#v", omitted)
		}

		declaredEmpty := chClustersToModel(t, map[string]AWSEnvClickHouseClusterModel{"ch": {
			ExtraDisks:     map[string]AWSEnvClickHouseNamedDiskModel{},
			ServerSettings: map[string]types.String{},
			Users:          map[string]common.ClickHouseUserModel{},
		}}, fragment)["ch"]
		if declaredEmpty.ExtraDisks == nil || declaredEmpty.ServerSettings == nil || declaredEmpty.Users == nil {
			t.Errorf("empty collections in the plan must read back empty, not null, got %#v", declaredEmpty)
		}
		if len(declaredEmpty.ExtraDisks)+len(declaredEmpty.ServerSettings)+len(declaredEmpty.Users) != 0 {
			t.Errorf("expected empty collections, got %#v", declaredEmpty)
		}
	})

	// Unset values come back as zero values; they must read as null so removing them from config plans a reset.
	t.Run("unset values read as null", func(t *testing.T) {
		c := clickHouseClusterToModel(AWSEnvClickHouseClusterModel{}, &sdk.AWSEnvSpecFragment_ClickHouseClusters{})
		if !c.Keeper.IsNull() || !c.Disk.Iops.IsNull() || !c.Disk.ThroughputMiBs.IsNull() {
			t.Errorf("expected null keeper/iops/throughput, got %v %v %v", c.Keeper, c.Disk.Iops, c.Disk.ThroughputMiBs)
		}
	})

	t.Run("a quota limit above MaxInt64 is rejected", func(t *testing.T) {
		overflows := uint64(math.MaxInt64) + 1
		fragment := minimalClusterFragment("ch")
		fragment.Quotas = []*sdk.ClickHouseQuotaSpecFragment{{
			Name:      "q",
			Intervals: []*sdk.ClickHouseQuotaSpecFragment_Intervals{{Duration: 3600, ReadRows: &overflows}},
		}}

		_, diags := clickHouseClustersToModel(map[string]AWSEnvClickHouseClusterModel{"ch": {}}, []*sdk.AWSEnvSpecFragment_ClickHouseClusters{fragment})
		if len(diags.Errors()) != 1 {
			t.Errorf("expected one out-of-range error, got %v", diags)
		}
	})

	t.Run("an unmanaged cluster's quota does not fail the read", func(t *testing.T) {
		overflows := uint64(math.MaxInt64) + 1
		console := minimalClusterFragment("console")
		console.Quotas = []*sdk.ClickHouseQuotaSpecFragment{{
			Name:      "q",
			Intervals: []*sdk.ClickHouseQuotaSpecFragment_Intervals{{Duration: 3600, ReadRows: &overflows}},
		}}
		clusters := []*sdk.AWSEnvSpecFragment_ClickHouseClusters{minimalClusterFragment("mine"), console}

		if got := chClustersToModel(t, map[string]AWSEnvClickHouseClusterModel{"mine": {}}, clusters...); len(got) != 1 {
			t.Errorf("expected only the managed cluster, got %#v", got)
		}
		if _, diags := clickHouseClustersToDataSourceModel(clusters); len(diags.Errors()) != 1 {
			t.Errorf("the data source exposes the cluster, so it must still reject its quota, got %v", diags)
		}
	})
}

func TestClickHouseUsersToModel(t *testing.T) {
	users := func(u ...*sdk.AWSEnvSpecFragment_ClickHouseClusters_Users) []*sdk.AWSEnvSpecFragment_ClickHouseClusters_Users {
		return u
	}

	t.Run("reserved users are dropped", func(t *testing.T) {
		prior := map[string]common.ClickHouseUserModel{"app": {}}
		got := clickHouseUsersToModel(prior, users(chUser("app"), chUser("grafana"), chUser("datadog"), nil))

		if _, ok := got["app"]; len(got) != 1 || !ok {
			t.Errorf("expected only app, got %#v", got)
		}
	})

	t.Run("the data source leaves reserved users out too", func(t *testing.T) {
		if got := clickHouseAllUsersToModel(users(chUser("app"), chUser("grafana"), chUser("datadog"))); len(got) != 1 {
			t.Errorf("expected only app, got %#v", got)
		}
		if got := clickHouseAllUsersToModel(nil); got == nil || len(got) != 0 {
			t.Errorf("a cluster without users must be an empty map, not null, got %#v", got)
		}
	})

	t.Run("enc_value comes from prior state, never from the API", func(t *testing.T) {
		prior := map[string]common.ClickHouseUserModel{"app": {
			Password: &common.ClickHouseUserPasswordModel{
				Type:     types.StringValue("SHA256_HEX"),
				EncValue: types.StringValue("kept-from-config"),
			},
		}}
		got := clickHouseUsersToModel(prior, users(chUser("app")))

		if got["app"].Password.EncValue.ValueString() != "kept-from-config" {
			t.Errorf("enc_value = %v, want the configured value", got["app"].Password.EncValue)
		}
	})

	t.Run("a user absent from prior state has a null enc_value", func(t *testing.T) {
		got := clickHouseUsersToModel(map[string]common.ClickHouseUserModel{}, users(chUser("app")))

		if !got["app"].Password.EncValue.IsNull() {
			t.Errorf("enc_value = %v, want null", got["app"].Password.EncValue)
		}
	})

	// Unset values come back as zero values; they must read as null so removing them from config plans a reset.
	t.Run("unset values read as null", func(t *testing.T) {
		prior := map[string]common.ClickHouseUserModel{"app": {}}
		got := clickHouseUsersToModel(prior, users(chUser("app")))["app"]
		if !got.Profile.IsNull() || !got.Quota.IsNull() || !got.Databases.IsNull() || !got.Grants.IsNull() {
			t.Errorf("expected null profile/quota/databases/grants, got %#v", got)
		}

		set := chUser("app")
		set.Profile, set.Quota = "p", "q"
		got = clickHouseUsersToModel(prior, users(set))["app"]
		if got.Profile.ValueString() != "p" || got.Quota.ValueString() != "q" {
			t.Errorf("set values must round-trip, got %v %v", got.Profile, got.Quota)
		}
	})

	t.Run("empty grants mirror the plan", func(t *testing.T) {
		empty := chUser("app")
		empty.Grants = []string{}

		got := clickHouseUsersToModel(map[string]common.ClickHouseUserModel{"app": {}}, users(empty))["app"]
		if !got.Grants.IsNull() {
			t.Errorf("grants was null in the plan, so [] must come back null, got %#v", got.Grants)
		}

		got = clickHouseUsersToModel(map[string]common.ClickHouseUserModel{"app": {Grants: chList(t)}}, users(empty))["app"]
		if got.Grants.IsNull() || len(got.Grants.Elements()) != 0 {
			t.Errorf("grants was [] in the plan, so [] must come back empty, got %#v", got.Grants)
		}
	})

	t.Run("databases follow config order", func(t *testing.T) {
		app := chUser("app")
		app.Databases = []*sdk.AWSEnvSpecFragment_ClickHouseClusters_Users_Databases{{Name: "b"}, {Name: "a"}}
		prior := map[string]common.ClickHouseUserModel{"app": {Databases: chList(t, "a", "b")}}

		dbs := chStrings(t, clickHouseUsersToModel(prior, users(app))["app"].Databases)
		if len(dbs) != 2 || dbs[0] != "a" {
			t.Errorf("expected config order, got %v", dbs)
		}
	})
}

func TestValidateClickHouseUserPasswords(t *testing.T) {
	user := func(encValue types.String) common.ClickHouseUserModel {
		return common.ClickHouseUserModel{
			Password: &common.ClickHouseUserPasswordModel{Type: types.StringValue("SHA256_HEX"), EncValue: encValue},
		}
	}
	type clusters = map[string]AWSEnvClickHouseClusterModel
	cluster := func(users map[string]common.ClickHouseUserModel) AWSEnvClickHouseClusterModel {
		return AWSEnvClickHouseClusterModel{Users: users}
	}

	t.Run("a new user needs a password", func(t *testing.T) {
		planned := clusters{"ch": cluster(map[string]common.ClickHouseUserModel{"app": user(types.StringNull())})}
		diags := common.ValidateClickHouseUserPasswords(nil, planned)
		if !diags.HasError() {
			t.Fatal("expected an error for a new user without enc_value")
		}
		withPath, ok := diags.Errors()[0].(diag.DiagnosticWithPath)
		if !ok {
			t.Fatalf("expected an attribute error, got %T", diags.Errors()[0])
		}
		want := path.Root("clickhouse_clusters").AtMapKey("ch").AtName("users").AtMapKey("app").AtName("password").AtName("enc_value")
		if got := withPath.Path(); !got.Equal(want) {
			t.Errorf("error path = %s, want %s", got, want)
		}
	})

	t.Run("an existing user may omit it", func(t *testing.T) {
		prior := clusters{"ch": cluster(map[string]common.ClickHouseUserModel{"app": user(types.StringValue("kept"))})}
		planned := clusters{"ch": cluster(map[string]common.ClickHouseUserModel{"app": user(types.StringNull())})}
		if diags := common.ValidateClickHouseUserPasswords(prior, planned); diags.HasError() {
			t.Errorf("unexpected diags: %v", diags)
		}
	})

	t.Run("the same user name in a new cluster is a new user", func(t *testing.T) {
		prior := clusters{"old": cluster(map[string]common.ClickHouseUserModel{"app": user(types.StringValue("kept"))})}
		planned := clusters{"new": cluster(map[string]common.ClickHouseUserModel{"app": user(types.StringNull())})}
		if !common.ValidateClickHouseUserPasswords(prior, planned).HasError() {
			t.Error("expected an error: the user does not exist in the new cluster")
		}
	})

	t.Run("a password type change needs a new password", func(t *testing.T) {
		prior := clusters{"ch": cluster(map[string]common.ClickHouseUserModel{"app": user(types.StringValue("kept"))})}
		changed := user(types.StringNull())
		changed.Password.Type = types.StringValue("DOUBLE_SHA1_HEX")
		planned := clusters{"ch": cluster(map[string]common.ClickHouseUserModel{"app": changed})}
		if !common.ValidateClickHouseUserPasswords(prior, planned).HasError() {
			t.Error("expected an error: the API ignores a type change without enc_value")
		}
	})

	t.Run("errors come in name order", func(t *testing.T) {
		missing := map[string]common.ClickHouseUserModel{"a": user(types.StringNull()), "b": user(types.StringNull()), "c": user(types.StringNull())}
		planned := clusters{"x": cluster(missing), "y": cluster(missing), "z": cluster(missing)}
		var want []string
		for _, c := range []string{"x", "y", "z"} {
			for _, u := range []string{"a", "b", "c"} {
				want = append(want, path.Root("clickhouse_clusters").AtMapKey(c).AtName("users").AtMapKey(u).AtName("password").AtName("enc_value").String())
			}
		}
		for range 10 {
			var got []string
			for _, d := range common.ValidateClickHouseUserPasswords(nil, planned).Errors() {
				if withPath, ok := d.(diag.DiagnosticWithPath); ok {
					got = append(got, withPath.Path().String())
				}
			}
			if !slices.Equal(got, want) {
				t.Fatalf("error paths = %v, want %v", got, want)
			}
		}
	})

	t.Run("a set or unknown enc_value passes", func(t *testing.T) {
		planned := clusters{"ch": cluster(map[string]common.ClickHouseUserModel{
			"app":   user(types.StringValue("x")),
			"other": user(types.StringUnknown()),
		})}
		if diags := common.ValidateClickHouseUserPasswords(nil, planned); diags.HasError() {
			t.Errorf("unexpected diags: %v", diags)
		}
	})
}

func TestClickHouseKeepersToModel(t *testing.T) {
	keeper := &sdk.AWSEnvSpecFragment_ClickHouseKeepers{
		Name:         "keeper",
		InstanceType: "t4g.large",
		Zones:        []string{"us-east-1a", "us-east-1b"},
		Replicas:     3,
		Disk:         sdk.AWSEnvSpecFragment_ClickHouseKeepers_Disk{SizeInGiB: 30},
	}

	t.Run("without prior state nothing is adopted", func(t *testing.T) {
		if got := clickHouseKeepersToModel(nil, []*sdk.AWSEnvSpecFragment_ClickHouseKeepers{keeper}); got != nil {
			t.Errorf("expected nil, got %#v", got)
		}
	})

	t.Run("zones follow config order", func(t *testing.T) {
		prior := map[string]AWSEnvClickHouseKeeperModel{"keeper": {Zones: chList(t, "us-east-1b", "us-east-1a")}}
		got := clickHouseKeepersToModel(prior, []*sdk.AWSEnvSpecFragment_ClickHouseKeepers{keeper})["keeper"]

		if zones := chStrings(t, got.Zones); zones[0] != "us-east-1b" {
			t.Errorf("expected config order, got %v", zones)
		}
		if got.Replicas.ValueInt64() != 3 || got.NodeType.ValueString() != "t4g.large" {
			t.Errorf("unexpected keeper: %#v", got)
		}
		if got.Disk.SizeGiB.ValueInt64() != 30 || !got.Disk.Iops.IsNull() {
			t.Errorf("unexpected disk: %#v", got.Disk)
		}
	})
}

func TestClickHouseDataSourceModelReportsEverything(t *testing.T) {
	mine := minimalClusterFragment("mine")
	mine.Users = []*sdk.AWSEnvSpecFragment_ClickHouseClusters_Users{chUser("app"), chUser("grafana")}
	clusters := []*sdk.AWSEnvSpecFragment_ClickHouseClusters{mine, minimalClusterFragment("made-in-the-console")}

	// Without prior state the resource owns nothing; the data source still reports everything.
	if got := chClustersToModel(t, nil, clusters...); got != nil {
		t.Errorf("resource mapper adopted %#v", got)
	}

	got, diags := clickHouseClustersToDataSourceModel(clusters)
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if len(got) != 2 {
		t.Fatalf("expected both clusters, got %d", len(got))
	}
	if _, ok := got["mine"].Users["app"]; len(got["mine"].Users) != 1 || !ok {
		t.Errorf("expected only app, without the reserved users, got %#v", got["mine"].Users)
	}
	if got, _ := clickHouseClustersToDataSourceModel(nil); got == nil || len(got) != 0 {
		t.Errorf("an env without clusters must be an empty map, not null, got %#v", got)
	}
	if got := clickHouseKeepersToDataSourceModel(nil); got == nil || len(got) != 0 {
		t.Errorf("an env without keepers must be an empty map, not null, got %#v", got)
	}
	bare := got["made-in-the-console"]
	if bare.Users == nil || bare.ExtraDisks == nil || bare.Profiles == nil || bare.Quotas == nil {
		t.Errorf("a cluster's maps must be empty, not null, got %#v", bare)
	}
	if bare.Connectivity == nil || !bare.Connectivity.SourceIPRanges.Equal(types.SetValueMust(types.StringType, []attr.Value{})) {
		t.Errorf("expected an empty set of source ranges, got %#v", bare.Connectivity)
	}

	keepers := clickHouseKeepersToDataSourceModel([]*sdk.AWSEnvSpecFragment_ClickHouseKeepers{{Name: "keeper", Replicas: 3}})
	if len(keepers) != 1 || keepers["keeper"].Replicas.ValueInt64() != 3 {
		t.Errorf("unexpected keepers: %#v", keepers)
	}
}

func TestClickHouseDataSourceStateHasEmptyCollections(t *testing.T) {
	ctx := context.Background()
	var sresp datasource.SchemaResponse
	(&AWSEnvDataSource{}).Schema(ctx, datasource.SchemaRequest{}, &sresp)
	state := tfsdk.State{Schema: sresp.Schema, Raw: tftypes.NewValue(sresp.Schema.Type().TerraformType(ctx), nil)}

	bare := minimalClusterFragment("bare")
	bare.Zones = nil
	bare.Users = []*sdk.AWSEnvSpecFragment_ClickHouseClusters_Users{chUser("app")}
	bare.Profiles = []*sdk.AWSEnvSpecFragment_ClickHouseClusters_Profiles{{Name: "p"}}
	clusters, diags := clickHouseClustersToDataSourceModel([]*sdk.AWSEnvSpecFragment_ClickHouseClusters{minimalClusterFragment("ch"), bare})
	diags.Append(state.SetAttribute(ctx, path.Root("clickhouse_clusters"), clusters)...)
	diags.Append(state.SetAttribute(ctx, path.Root("clickhouse_keepers"), clickHouseKeepersToDataSourceModel(nil))...)
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}

	bareCluster := path.Root("clickhouse_clusters").AtMapKey("bare")
	user := bareCluster.AtName("users").AtMapKey("app")
	for _, p := range []path.Path{bareCluster.AtName("zones"), user.AtName("databases"), user.AtName("grants")} {
		var l types.List
		if diags := state.GetAttribute(ctx, p, &l); diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}
		if l.IsNull() || len(l.Elements()) != 0 {
			t.Errorf("%s: expected an empty list, got %v", p, l)
		}
	}
	keepers := clickHouseKeepersToDataSourceModel([]*sdk.AWSEnvSpecFragment_ClickHouseKeepers{{Name: "keeper"}})
	if zones := keepers["keeper"].Zones; zones.IsNull() || len(zones.Elements()) != 0 {
		t.Errorf("keeper zones: expected an empty list, got %v", zones)
	}

	cluster := path.Root("clickhouse_clusters").AtMapKey("ch")
	for _, p := range []path.Path{path.Root("clickhouse_keepers"), cluster.AtName("users"), cluster.AtName("extra_disks"), cluster.AtName("profiles"), cluster.AtName("quotas"),
		cluster.AtName("server_settings"), bareCluster.AtName("profiles").AtMapKey("p").AtName("settings")} {
		var m types.Map
		if diags := state.GetAttribute(ctx, p, &m); diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}
		if m.IsNull() || len(m.Elements()) != 0 {
			t.Errorf("%s: expected an empty map, got %v", p, m)
		}
	}
}

func TestUpdateUsesPatchSoConsoleClustersSurvive(t *testing.T) {
	model := AWSEnvModel{
		Name:               types.StringValue("env"),
		Region:             types.StringValue("us-east-1"),
		CIDR:               types.StringValue("10.0.0.0/16"),
		AWSAccountID:       types.StringValue("111122223333"),
		Zones:              types.ListNull(types.StringType),
		ClickHouseClusters: map[string]AWSEnvClickHouseClusterModel{"mine": minimalClusterModel()},
		ClickHouseKeepers: map[string]AWSEnvClickHouseKeeperModel{"keeper": {
			NodeType: types.StringValue("t4g.large"),
			Zones:    types.ListNull(types.StringType),
			Disk:     &AWSEnvClickHouseKeeperDiskModel{SizeGiB: types.Int64Value(30)},
		}},
	}

	_, update, diags := model.toSDK(context.Background(), nil, common.ClickHouseNames{})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}

	// The flat list replaces everything the API exposes; the patch does not.
	if update.Spec.ClickHouseClusters != nil || update.Spec.ClickHouseKeepers != nil {
		t.Errorf("an update must not send the replace-all list: %#v", update.Spec)
	}
	if update.Spec.ClickHouseClustersPatch == nil || len(update.Spec.ClickHouseClustersPatch.Replace) != 1 {
		t.Fatalf("unexpected cluster patch: %#v", update.Spec.ClickHouseClustersPatch)
	}
	if update.Spec.ClickHouseClustersPatch.Replace[0].Name != "mine" {
		t.Errorf("unexpected cluster: %#v", update.Spec.ClickHouseClustersPatch.Replace[0])
	}
	if update.Spec.ClickHouseKeepersPatch == nil || len(update.Spec.ClickHouseKeepersPatch.Replace) != 1 {
		t.Errorf("unexpected keeper patch: %#v", update.Spec.ClickHouseKeepersPatch)
	}

	// Nothing was dropped from the configuration, so nothing is named for deletion.
	if update.Spec.ClickHouseClustersPatch.Delete != nil {
		t.Errorf("unexpected deletes: %v", update.Spec.ClickHouseClustersPatch.Delete)
	}
}

func TestUpdateNamesDroppedClickHouseEntriesForDeletion(t *testing.T) {
	prior := AWSEnvModel{
		ClickHouseClusters: map[string]AWSEnvClickHouseClusterModel{"keep": minimalClusterModel(), "dropped": minimalClusterModel()},
		ClickHouseKeepers:  map[string]AWSEnvClickHouseKeeperModel{"old-keeper": {}},
	}
	planned := AWSEnvModel{ClickHouseClusters: map[string]AWSEnvClickHouseClusterModel{"keep": minimalClusterModel()}}

	_, update, diags := planned.toSDK(context.Background(), &prior, common.ClickHouseNames{})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}

	clusters := update.Spec.ClickHouseClustersPatch
	if clusters == nil || clusters.Replace != nil || len(clusters.Delete) != 1 || clusters.Delete[0] != "dropped" {
		t.Errorf("expected only a delete for the dropped cluster, got %#v", clusters)
	}
	keepers := update.Spec.ClickHouseKeepersPatch
	if keepers == nil || keepers.Replace != nil || len(keepers.Delete) != 1 || keepers.Delete[0] != "old-keeper" {
		t.Errorf("expected only a delete for the dropped keeper, got %#v", keepers)
	}
}

func TestUpdateResendsUnconfirmedClickHouseEntries(t *testing.T) {
	unconfirmed := minimalClusterModel()
	unconfirmed.Connectivity = &common.ClickHouseConnectivityModel{
		SourceIPRanges:  types.SetValueMust(types.StringType, []attr.Value{types.StringValue("192.0.2.0/24")}),
		HostnameAliases: types.SetValueMust(types.StringType, []attr.Value{types.StringValue("alias")}),
	}
	prior := AWSEnvModel{ClickHouseClusters: map[string]AWSEnvClickHouseClusterModel{
		"same": minimalClusterModel(), "unconfirmed": unconfirmed, "dropped": minimalClusterModel(),
	}}
	planned := AWSEnvModel{ClickHouseClusters: map[string]AWSEnvClickHouseClusterModel{
		"same": minimalClusterModel(), "unconfirmed": unconfirmed,
	}}

	_, update, diags := planned.toSDK(context.Background(), &prior, common.ClickHouseNames{Clusters: []string{"unconfirmed", "dropped"}})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}

	clusters := update.Spec.ClickHouseClustersPatch
	if clusters == nil || len(clusters.Replace) != 1 || clusters.Replace[0].Name != "unconfirmed" {
		t.Fatalf("expected only the unconfirmed cluster resent, got %#v", clusters)
	}
	require.NotNil(t, clusters.Replace[0].Connectivity)
	require.Equal(t, []string{"192.0.2.0/24"}, clusters.Replace[0].Connectivity.SourceIPRanges.Value())
	require.Equal(t, []string{"alias"}, clusters.Replace[0].Connectivity.HostnameAliases.Value())
	if !slices.Equal(clusters.Delete, []string{"dropped"}) {
		t.Errorf("an unconfirmed cluster dropped from the config may still exist, so it must be deleted, got %v", clusters.Delete)
	}
}

func TestReadClearsUnconfirmedClickHouse(t *testing.T) {
	ctx := context.Background()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":{"awsEnv":{"name":"env","spec":{"clickHouseClusters":[{"name":"ch"}]}}}}`)
	}))
	t.Cleanup(srv.Close)
	r := newAWSResource(sdk.NewClient(srv.Client(), srv.URL, nil))
	cfg := awsSchema(t)
	state := tfsdk.State{Schema: cfg.Schema, Raw: buildConfig(t, cfg, map[string]func(tftypes.Type) tftypes.Value{
		"name": func(at tftypes.Type) tftypes.Value { return tftypes.NewValue(at, "env") },
	})}

	resp := resource.ReadResponse{State: state}
	newPrivateState(&resp.Private)
	if diags := common.SetClickHouseUnconfirmed(ctx, resp.Private, common.ClickHouseNames{Clusters: []string{"ch"}}); diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	r.Read(ctx, resource.ReadRequest{State: state, Private: resp.Private}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read failed: %v", resp.Diagnostics)
	}
	if got, _ := common.GetClickHouseUnconfirmed(ctx, resp.Private); !got.IsEmpty() {
		t.Errorf("a refresh settles which entries exist, so the marker must be cleared, got %+v", got)
	}
}

func TestUpdateResendsOnlyChangedClickHouseEntries(t *testing.T) {
	keeper := AWSEnvClickHouseKeeperModel{
		NodeType: types.StringValue("t4g.large"),
		Zones:    types.ListNull(types.StringType),
		Disk:     &AWSEnvClickHouseKeeperDiskModel{SizeGiB: types.Int64Value(30)},
	}
	resized := minimalClusterModel()
	resized.Disk = &AWSEnvClickHouseClusterDiskModel{SizeGiB: types.Int64Value(200)}

	prior := AWSEnvModel{
		Tags:               []common.KeyValueModel{{Key: types.StringValue("team"), Value: types.StringValue("a")}},
		ClickHouseClusters: map[string]AWSEnvClickHouseClusterModel{"same": minimalClusterModel(), "resized": minimalClusterModel()},
		ClickHouseKeepers:  map[string]AWSEnvClickHouseKeeperModel{"keeper": keeper},
	}

	// Replace rewrites whole entries, so a tag-only change must not resend clusters.
	tagOnly := prior
	tagOnly.Tags = []common.KeyValueModel{{Key: types.StringValue("team"), Value: types.StringValue("b")}}
	_, update, diags := tagOnly.toSDK(context.Background(), &prior, common.ClickHouseNames{})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if update.Spec.ClickHouseClustersPatch != nil || update.Spec.ClickHouseKeepersPatch != nil {
		t.Errorf("unchanged entries must not be resent, got %#v / %#v", update.Spec.ClickHouseClustersPatch, update.Spec.ClickHouseKeepersPatch)
	}

	planned := prior
	planned.ClickHouseClusters = map[string]AWSEnvClickHouseClusterModel{"same": minimalClusterModel(), "resized": resized, "added": minimalClusterModel()}
	_, update, diags = planned.toSDK(context.Background(), &prior, common.ClickHouseNames{})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	clusters := update.Spec.ClickHouseClustersPatch
	if clusters == nil || len(clusters.Replace) != 2 || clusters.Replace[0].Name != "added" || clusters.Replace[1].Name != "resized" || clusters.Delete != nil {
		t.Errorf("expected only added and resized replaced, got %#v", clusters)
	}
	if update.Spec.ClickHouseKeepersPatch != nil {
		t.Errorf("an unchanged keeper must not be resent, got %#v", update.Spec.ClickHouseKeepersPatch)
	}
}

func TestUpdateResendsClickHousePasswordsOnlyWhenChanged(t *testing.T) {
	type passwords = map[string]*common.ClickHouseUserPasswordModel
	password := func(passwordType, encValue string) *common.ClickHouseUserPasswordModel {
		return &common.ClickHouseUserPasswordModel{Type: types.StringValue(passwordType), EncValue: types.StringValue(encValue)}
	}
	env := func(diskGiB int64, users passwords) AWSEnvModel {
		c := minimalClusterModel()
		c.Disk = &AWSEnvClickHouseClusterDiskModel{SizeGiB: types.Int64Value(diskGiB)}
		c.Users = map[string]common.ClickHouseUserModel{}
		for name, p := range users {
			c.Users[name] = common.ClickHouseUserModel{Databases: types.ListNull(types.StringType), Grants: types.ListNull(types.StringType), Password: p}
		}
		return AWSEnvModel{ClickHouseClusters: map[string]AWSEnvClickHouseClusterModel{"ch": c}}
	}
	sentPasswords := func(users []*sdk.AWSEnvClickHouseUserSpecInput) map[string]string {
		sent := map[string]string{}
		for _, u := range users {
			sent[u.Name] = ""
			if u.Password != nil && u.Password.EncValue != nil {
				sent[u.Name] = *u.Password.EncValue
			}
		}
		return sent
	}
	prior := env(100, passwords{"alice": password("SHA256_HEX", "a1"), "bob": password("SHA256_HEX", "b1")})

	tests := []struct {
		name        string
		diskGiB     int64
		users       passwords
		unconfirmed common.ClickHouseNames
		want        map[string]string // enc_value sent per user, "" for none; nil when the cluster is not resent
	}{
		{
			name:    "unchanged users resend nothing",
			diskGiB: 100,
			users:   passwords{"alice": password("SHA256_HEX", "a1"), "bob": password("SHA256_HEX", "b1")},
		},
		{
			name:    "a disk resize leaves the passwords alone",
			diskGiB: 200,
			users:   passwords{"alice": password("SHA256_HEX", "a1"), "bob": password("SHA256_HEX", "b1")},
			want:    map[string]string{"alice": "", "bob": ""},
		},
		{
			name:    "a changed enc_value is sent",
			diskGiB: 100,
			users:   passwords{"alice": password("SHA256_HEX", "a2"), "bob": password("SHA256_HEX", "b1")},
			want:    map[string]string{"alice": "a2", "bob": ""},
		},
		{
			name:    "a changed type is sent with its enc_value",
			diskGiB: 100,
			users:   passwords{"alice": password("DOUBLE_SHA1_HEX", "a1"), "bob": password("SHA256_HEX", "b1")},
			want:    map[string]string{"alice": "a1", "bob": ""},
		},
		{
			name:    "a new user gets its password",
			diskGiB: 100,
			users:   passwords{"alice": password("SHA256_HEX", "a1"), "bob": password("SHA256_HEX", "b1"), "carol": password("SHA256_HEX", "c1")},
			want:    map[string]string{"alice": "", "bob": "", "carol": "c1"},
		},
		{
			name:        "an unconfirmed cluster may lack its users, so every password is sent",
			diskGiB:     100,
			users:       passwords{"alice": password("SHA256_HEX", "a1"), "bob": password("SHA256_HEX", "b1")},
			unconfirmed: common.ClickHouseNames{Clusters: []string{"ch"}},
			want:        map[string]string{"alice": "a1", "bob": "b1"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			planned := env(tt.diskGiB, tt.users)
			create, update, diags := planned.toSDK(context.Background(), &prior, tt.unconfirmed)
			if diags.HasError() {
				t.Fatalf("unexpected diags: %v", diags)
			}

			patch := update.Spec.ClickHouseClustersPatch
			if tt.want == nil {
				if patch != nil {
					t.Fatalf("expected no cluster patch, got %#v", patch)
				}
			} else {
				if patch == nil || len(patch.Replace) != 1 {
					t.Fatalf("expected the cluster resent, got %#v", patch)
				}
				if got := sentPasswords(patch.Replace[0].Users); !reflect.DeepEqual(got, tt.want) {
					t.Errorf("sent passwords = %v, want %v", got, tt.want)
				}
			}

			// The create input and the planned model, which becomes the new state, keep every enc_value.
			wantAll := map[string]string{}
			for name, p := range tt.users {
				wantAll[name] = p.EncValue.ValueString()
			}
			if got := sentPasswords(create.Spec.ClickHouseClusters[0].Users); !reflect.DeepEqual(got, wantAll) {
				t.Errorf("create sent passwords = %v, want %v", got, wantAll)
			}
			if !reflect.DeepEqual(planned, env(tt.diskGiB, tt.users)) {
				t.Errorf("toSDK must not modify the planned model, got %#v", planned.ClickHouseClusters)
			}
		})
	}
}

func TestUpdateWithoutClickHouseSendsNoPatch(t *testing.T) {
	_, update, diags := AWSEnvModel{}.toSDK(context.Background(), &AWSEnvModel{}, common.ClickHouseNames{})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if update.Spec.ClickHouseClustersPatch != nil || update.Spec.ClickHouseKeepersPatch != nil {
		t.Errorf("an env without clusters must leave the API's entries untouched, got %#v / %#v", update.Spec.ClickHouseClustersPatch, update.Spec.ClickHouseKeepersPatch)
	}
}

func TestClickHouseNamesToDelete(t *testing.T) {
	prior := map[string]AWSEnvClickHouseClusterModel{"keep": minimalClusterModel(), "dropped": minimalClusterModel()}
	planned := map[string]AWSEnvClickHouseClusterModel{"keep": minimalClusterModel(), "new": minimalClusterModel()}

	got := common.ClickHouseNamesToDelete(prior, planned)
	if len(got) != 1 || got[0] != "dropped" {
		t.Errorf("expected [dropped], got %v", got)
	}

	// A console cluster is in neither list, so it is never named for deletion.
	if got := common.ClickHouseNamesToDelete(nil, planned); got != nil {
		t.Errorf("expected nil with no prior state, got %v", got)
	}
	if got := common.ClickHouseNamesToDelete(prior, prior); got != nil {
		t.Errorf("expected nil when nothing was dropped, got %v", got)
	}

	// Map iteration is random, so deletes come back sorted for a stable request.
	many := map[string]AWSEnvClickHouseClusterModel{"c": {}, "a": {}, "b": {}}
	if got := common.ClickHouseNamesToDelete(many, nil); len(got) != 3 || got[0] != "a" || got[2] != "c" {
		t.Errorf("expected sorted [a b c], got %v", got)
	}
}

func TestClickHouseCollisionDetection(t *testing.T) {
	state := map[string]AWSEnvClickHouseClusterModel{"mine": minimalClusterModel()}
	plan := map[string]AWSEnvClickHouseClusterModel{"mine": minimalClusterModel(), "prod-ch": minimalClusterModel()}

	added := common.ClickHouseNamesAdded(state, plan)
	if len(added) != 1 || added[0] != "prod-ch" {
		t.Fatalf("expected [prod-ch], got %v", added)
	}

	// The console cluster carries the planned name: adding it would overwrite, not create.
	if got := common.ClickHouseCollisions(added, []string{"mine", "prod-ch"}); len(got) != 1 || got[0] != "prod-ch" {
		t.Errorf("expected [prod-ch], got %v", got)
	}
	if got := common.ClickHouseCollisions(added, []string{"mine"}); got != nil {
		t.Errorf("expected no collisions, got %v", got)
	}
	if got := common.ClickHouseCollisions(nil, []string{"mine"}); got != nil {
		t.Errorf("expected no collisions with nothing added, got %v", got)
	}
}

func TestRejectClickHouseCollisionsAtApply(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":{"awsEnv":{"name":"env","spec":{"clickHouseClusters":[{"name":"mine"},{"name":"prod-ch"}],"clickHouseKeepers":[{"name":"keeper"},{"name":"console-keeper"}]}}}}`)
	}))
	t.Cleanup(srv.Close)
	r := newAWSResource(sdk.NewClient(srv.Client(), srv.URL, nil))

	state := map[string]AWSEnvClickHouseClusterModel{"mine": minimalClusterModel()}

	// A name that was unknown at plan time resolves to the console cluster's name by apply.
	diags := common.ValidateClickHouseAgainstEnv(context.Background(), "env", true,
		state, map[string]AWSEnvClickHouseClusterModel{"mine": minimalClusterModel(), "prod-ch": minimalClusterModel()},
		nil, map[string]AWSEnvClickHouseKeeperModel{"console-keeper": {}}, r.readEnvClickHouse)
	if len(diags.Errors()) != 2 {
		t.Fatalf("expected a cluster and a keeper collision, got %v", diags)
	}
	for _, d := range diags.Errors() {
		if !strings.Contains(d.Detail(), `"env:clusters=mine,prod-ch;keepers=console-keeper"`) {
			t.Errorf("expected the import ID that keeps owned entries and takes over the colliding ones, got %q", d.Detail())
		}
	}

	if diags := common.ValidateClickHouseAgainstEnv(context.Background(), "env", true,
		state, map[string]AWSEnvClickHouseClusterModel{"mine": minimalClusterModel(), "fresh": minimalClusterModel()},
		nil, map[string]AWSEnvClickHouseKeeperModel(nil), r.readEnvClickHouse); diags.HasError() {
		t.Fatalf("expected no collision for a new name, got %v", diags)
	}
}

func TestValidateClickHouseKeeperReferences(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":{"awsEnv":{"name":"env","spec":{"clickHouseClusters":[{"name":"ch1","keeper":"keeper"},{"name":"console-ch","keeper":"shared"}],"clickHouseKeepers":[{"name":"keeper"},{"name":"shared"},{"name":"console-keeper"}]}}}}`)
	}))
	t.Cleanup(srv.Close)
	r := newAWSResource(sdk.NewClient(srv.Client(), srv.URL, nil))

	clusterWith := func(keeper types.String) map[string]AWSEnvClickHouseClusterModel {
		c := minimalClusterModel()
		c.Keeper = keeper
		return map[string]AWSEnvClickHouseClusterModel{"ch1": c}
	}
	keepers := func(names ...string) map[string]AWSEnvClickHouseKeeperModel {
		m := map[string]AWSEnvClickHouseKeeperModel{}
		for _, n := range names {
			m[n] = AWSEnvClickHouseKeeperModel{}
		}
		return m
	}
	priorClusters := clusterWith(types.StringValue("keeper"))
	priorKeepers := keepers("keeper", "shared")

	cases := []struct {
		name           string
		envExists      bool
		priorClusters  map[string]AWSEnvClickHouseClusterModel
		priorKeepers   map[string]AWSEnvClickHouseKeeperModel
		clusters       map[string]AWSEnvClickHouseClusterModel
		keepers        map[string]AWSEnvClickHouseKeeperModel
		wantErrorPaths []path.Path
		wantRequest    bool
	}{
		{
			name:      "an unchanged plan does not read the env",
			envExists: true, priorClusters: priorClusters, priorKeepers: priorKeepers,
			clusters: priorClusters, keepers: priorKeepers,
		},
		{
			name:      "deleting the Keeper a planned cluster uses",
			envExists: true, priorClusters: priorClusters, priorKeepers: priorKeepers,
			clusters: priorClusters, keepers: keepers("shared"),
			wantErrorPaths: []path.Path{path.Root("clickhouse_clusters").AtMapKey("ch1").AtName("keeper")},
			wantRequest:    true,
		},
		{
			name:      "re-pointing the cluster in the same change",
			envExists: true, priorClusters: priorClusters, priorKeepers: priorKeepers,
			clusters: clusterWith(types.StringValue("shared")), keepers: keepers("shared"),
			wantRequest: true,
		},
		{
			name:      "detaching the cluster in the same change",
			envExists: true, priorClusters: priorClusters, priorKeepers: priorKeepers,
			clusters: clusterWith(types.StringNull()), keepers: keepers("shared"),
			wantRequest: true,
		},
		{
			name:      "pointing at a console Keeper",
			envExists: true, priorClusters: priorClusters, priorKeepers: priorKeepers,
			clusters: clusterWith(types.StringValue("console-keeper")), keepers: priorKeepers,
			wantRequest: true,
		},
		{
			name:      "an unchanged console Keeper reference does not read the env",
			envExists: true, priorClusters: clusterWith(types.StringValue("console-keeper")), priorKeepers: priorKeepers,
			clusters: clusterWith(types.StringValue("console-keeper")), keepers: priorKeepers,
		},
		{
			name:      "pointing at a Keeper the env does not have",
			envExists: true, priorClusters: priorClusters, priorKeepers: priorKeepers,
			clusters: clusterWith(types.StringValue("typo")), keepers: priorKeepers,
			wantErrorPaths: []path.Path{path.Root("clickhouse_clusters").AtMapKey("ch1").AtName("keeper")},
			wantRequest:    true,
		},
		{
			name:      "an unknown Keeper is left to the apply",
			envExists: true, priorClusters: priorClusters, priorKeepers: priorKeepers,
			clusters: clusterWith(types.StringUnknown()), keepers: priorKeepers,
		},
		{
			name:      "deleting a Keeper a console cluster uses",
			envExists: true, priorClusters: priorClusters, priorKeepers: priorKeepers,
			clusters: priorClusters, keepers: keepers("keeper"),
			wantErrorPaths: []path.Path{path.Root("clickhouse_keepers")},
			wantRequest:    true,
		},
		{
			name:     "a new env has only the configured Keepers",
			clusters: clusterWith(types.StringValue("console-keeper")), keepers: keepers("keeper"),
			wantErrorPaths: []path.Path{path.Root("clickhouse_clusters").AtMapKey("ch1").AtName("keeper")},
		},
		{
			name:     "a new env with its Keeper configured",
			clusters: priorClusters, keepers: keepers("keeper"),
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			requests.Store(0)
			diags := common.ValidateClickHouseAgainstEnv(context.Background(), "env", c.envExists, c.priorClusters, c.clusters, c.priorKeepers, c.keepers, r.readEnvClickHouse)

			var got []path.Path
			for _, d := range diags.Errors() {
				withPath, ok := d.(diag.DiagnosticWithPath)
				if !ok {
					t.Fatalf("expected an attribute error, got %v", d)
				}
				got = append(got, withPath.Path())
			}
			if !slices.EqualFunc(got, c.wantErrorPaths, func(a, b path.Path) bool { return a.Equal(b) }) {
				t.Errorf("expected errors at %v, got %v", c.wantErrorPaths, diags)
			}
			if requested := requests.Load() > 0; requested != c.wantRequest {
				t.Errorf("expected an env read: %v, got %d requests", c.wantRequest, requests.Load())
			}
		})
	}
}

// The framework's private state type is internal, so tests allocate it the way the server would.
func TestEmptyClickHouseMapRemovesTheLastEntry(t *testing.T) {
	ctx := context.Background()
	cfg := awsSchema(t)
	clusters := func(names ...string) func(tftypes.Type) tftypes.Value {
		return func(at tftypes.Type) tftypes.Value {
			mapType, ok := at.(tftypes.Map)
			if !ok {
				t.Fatalf("expected a map type, got %T", at)
			}
			objType, ok := mapType.ElementType.(tftypes.Object)
			if !ok {
				t.Fatalf("expected an object element type, got %T", mapType.ElementType)
			}
			elems := map[string]tftypes.Value{}
			for _, n := range names {
				vals := map[string]tftypes.Value{}
				for name, attrType := range objType.AttributeTypes {
					vals[name] = tftypes.NewValue(attrType, nil)
				}
				elems[n] = tftypes.NewValue(objType, vals)
			}
			return tftypes.NewValue(mapType, elems)
		}
	}
	env := func(clusters func(tftypes.Type) tftypes.Value) tftypes.Value {
		return buildConfig(t, cfg, map[string]func(tftypes.Type) tftypes.Value{
			"name":                       func(at tftypes.Type) tftypes.Value { return tftypes.NewValue(at, "env") },
			"allow_clickhouse_data_loss": func(at tftypes.Type) tftypes.Value { return tftypes.NewValue(at, true) },
			"clickhouse_clusters":        clusters,
		})
	}
	var sent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(string(body), "mutation") {
			sent = string(body)
			fmt.Fprint(w, `{"data":{"updateAWSEnv":{"specRevision":2,"spec":{"clickHouseClusters":[{"name":"console"}]}}}}`)
			return
		}
		fmt.Fprint(w, `{"data":{"awsEnv":{"name":"env","spec":{"clickHouseClusters":[{"name":"console"}]}}}}`)
	}))
	t.Cleanup(srv.Close)
	r := newAWSResource(sdk.NewClient(srv.Client(), srv.URL, nil))
	assertEmpty := func(t *testing.T, s tfsdk.State) {
		t.Helper()
		var m types.Map
		if diags := s.GetAttribute(ctx, path.Root("clickhouse_clusters"), &m); diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}
		if m.IsNull() || m.IsUnknown() || len(m.Elements()) != 0 {
			t.Errorf("a configured {} must stay {} in state, got %v", m)
		}
	}

	prior, plan := env(clusters("ch")), env(clusters())
	updated := resource.UpdateResponse{State: tfsdk.State{Schema: cfg.Schema, Raw: prior}}
	newPrivateState(&updated.Private)
	r.Update(ctx, resource.UpdateRequest{
		Config:  tfsdk.Config{Schema: cfg.Schema, Raw: plan},
		Plan:    tfsdk.Plan{Schema: cfg.Schema, Raw: plan},
		State:   tfsdk.State{Schema: cfg.Schema, Raw: prior},
		Private: updated.Private,
	}, &updated)
	if updated.Diagnostics.HasError() {
		t.Fatalf("update failed: %v", updated.Diagnostics)
	}
	if !strings.Contains(sent, `"delete":["ch"]`) {
		t.Errorf("expected the last cluster deleted, sent %s", sent)
	}
	assertEmpty(t, updated.State)

	read := resource.ReadResponse{State: updated.State}
	newPrivateState(&read.Private)
	r.Read(ctx, resource.ReadRequest{State: updated.State, Private: read.Private}, &read)
	if read.Diagnostics.HasError() {
		t.Fatalf("read failed: %v", read.Diagnostics)
	}
	assertEmpty(t, read.State)
}

func newPrivateState[T any](field *T) {
	v := reflect.ValueOf(field).Elem()
	v.Set(reflect.New(v.Type().Elem()))
}

func TestImportTakesOnlyListedClickHouse(t *testing.T) {
	ctx := context.Background()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":{"awsEnv":{"name":"env","spec":{
			"clickHouseClusters":[{"name":"ch1","connectivity":{"sourceIPRanges":["192.0.2.0/24","192.0.2.0/24"],"hostnameAliases":["alias"]}},{"name":"console-ch"}],
			"clickHouseKeepers":[{"name":"keeper"},{"name":"console-keeper"}]
		}}}}`)
	}))
	t.Cleanup(srv.Close)
	r := newAWSResource(sdk.NewClient(srv.Client(), srv.URL, nil))

	var sresp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &sresp)

	importAndRead := func(t *testing.T, id string) (resource.ImportStateResponse, resource.ReadResponse) {
		t.Helper()
		imported := resource.ImportStateResponse{State: tfsdk.State{Schema: sresp.Schema, Raw: tftypes.NewValue(sresp.Schema.Type().TerraformType(ctx), nil)}}
		newPrivateState(&imported.Private)
		r.ImportState(ctx, resource.ImportStateRequest{ID: id}, &imported)
		if imported.Diagnostics.HasError() {
			return imported, resource.ReadResponse{}
		}
		read := resource.ReadResponse{State: imported.State, Private: imported.Private}
		r.Read(ctx, resource.ReadRequest{State: imported.State, Private: imported.Private}, &read)
		return imported, read
	}
	keys := func(t *testing.T, s tfsdk.State, attribute string) []string {
		t.Helper()
		var m types.Map
		if diags := s.GetAttribute(ctx, path.Root(attribute), &m); diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}
		if m.IsNull() {
			return nil
		}
		return common.SortedKeys(m.Elements())
	}

	t.Run("a plain env name takes none", func(t *testing.T) {
		_, read := importAndRead(t, "env")
		if read.Diagnostics.HasError() {
			t.Fatalf("read failed: %v", read.Diagnostics)
		}
		var allow types.Bool
		read.Diagnostics.Append(read.State.GetAttribute(ctx, path.Root("allow_clickhouse_data_loss"), &allow)...)
		if allow.IsNull() || allow.ValueBool() {
			t.Errorf("expected allow_clickhouse_data_loss = false after import so the first plan shows no diff, got %v", allow)
		}
		if got := keys(t, read.State, "clickhouse_clusters"); got != nil {
			t.Errorf("expected no clusters, got %v", got)
		}
		if got := keys(t, read.State, "clickhouse_keepers"); got != nil {
			t.Errorf("expected no keepers, got %v", got)
		}
	})

	t.Run("listed entries are taken and the rest stay unmanaged", func(t *testing.T) {
		_, read := importAndRead(t, "env:clusters=ch1;keepers=keeper")
		if read.Diagnostics.HasError() {
			t.Fatalf("read failed: %v", read.Diagnostics)
		}
		var name types.String
		read.Diagnostics.Append(read.State.GetAttribute(ctx, path.Root("name"), &name)...)
		if name.ValueString() != "env" {
			t.Errorf("expected the env name without the list, got %q", name.ValueString())
		}
		if got := keys(t, read.State, "clickhouse_clusters"); !slices.Equal(got, []string{"ch1"}) {
			t.Errorf("expected [ch1], got %v", got)
		}
		if got := keys(t, read.State, "clickhouse_keepers"); !slices.Equal(got, []string{"keeper"}) {
			t.Errorf("expected [keeper], got %v", got)
		}
		var connectivity common.ClickHouseConnectivityModel
		p := path.Root("clickhouse_clusters").AtMapKey("ch1").AtName("connectivity")
		if diags := read.State.GetAttribute(ctx, p, &connectivity); diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}
		want := types.SetValueMust(types.StringType, []attr.Value{types.StringValue("192.0.2.0/24")})
		aliases := types.SetValueMust(types.StringType, []attr.Value{types.StringValue("alias")})
		if !connectivity.SourceIPRanges.Equal(want) || !connectivity.HostnameAliases.Equal(aliases) {
			t.Errorf("expected imported settings with duplicate ranges collapsed, got %#v", connectivity)
		}

		// Later reads must keep only what state holds, not re-take the list.
		if left, _ := common.GetClickHouseImport(ctx, read.Private); !left.IsEmpty() {
			t.Errorf("the read must clear the import list, got %+v", left)
		}
	})

	t.Run("a name the env does not have fails the import", func(t *testing.T) {
		_, read := importAndRead(t, "env:clusters=ch1,typo")
		if !read.Diagnostics.HasError() {
			t.Fatal("expected the missing cluster to fail the read")
		}
	})

	t.Run("a malformed ID fails before reading", func(t *testing.T) {
		imported, _ := importAndRead(t, "env:clusters")
		if !imported.Diagnostics.HasError() {
			t.Fatal("expected the malformed ID to fail the import")
		}
	})
}

func TestFailedUpdateRecordsAddedClickHouse(t *testing.T) {
	ctx := context.Background()
	cfg := awsSchema(t)

	entries := func(names ...string) func(tftypes.Type) tftypes.Value {
		return func(at tftypes.Type) tftypes.Value {
			mapType, ok := at.(tftypes.Map)
			if !ok {
				t.Fatalf("expected a map type, got %T", at)
			}
			objType, ok := mapType.ElementType.(tftypes.Object)
			if !ok {
				t.Fatalf("expected an object element type, got %T", mapType.ElementType)
			}
			elems := map[string]tftypes.Value{}
			for _, n := range names {
				vals := map[string]tftypes.Value{}
				for name, attrType := range objType.AttributeTypes {
					vals[name] = tftypes.NewValue(attrType, nil)
				}
				if _, ok := vals["image"]; ok && n == "new" {
					vals["image"] = tftypes.NewValue(objType.AttributeTypes["image"], tftypes.UnknownValue)
				}
				elems[n] = tftypes.NewValue(objType, vals)
			}
			return tftypes.NewValue(mapType, elems)
		}
	}
	env := func(clusters, keepers func(tftypes.Type) tftypes.Value) tftypes.Value {
		return buildConfig(t, cfg, map[string]func(tftypes.Type) tftypes.Value{
			"name":                func(at tftypes.Type) tftypes.Value { return tftypes.NewValue(at, "env") },
			"clickhouse_clusters": clusters,
			"clickhouse_keepers":  keepers,
		})
	}
	none := func(at tftypes.Type) tftypes.Value { return tftypes.NewValue(at, nil) }
	prior := env(entries("ch"), none)
	plan := env(entries("ch", "new"), entries("keeper"))

	updateFrom := func(t *testing.T, from tftypes.Value, unconfirmed common.ClickHouseNames, liveClusters, mutation string) (resource.UpdateResponse, *string) {
		var sent string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			w.Header().Set("Content-Type", "application/json")
			if !strings.Contains(string(body), "mutation") {
				fmt.Fprintf(w, `{"data":{"awsEnv":{"name":"env","spec":{"clickHouseClusters":%s}}}}`, liveClusters)
				return
			}
			_, sent, _ = strings.Cut(string(body), `"variables":`)
			if mutation == "" {
				w.WriteHeader(http.StatusBadGateway)
				return
			}
			fmt.Fprint(w, mutation)
		}))
		t.Cleanup(srv.Close)
		r := newAWSResource(sdk.NewClient(srv.Client(), srv.URL, nil))

		resp := resource.UpdateResponse{State: tfsdk.State{Schema: cfg.Schema, Raw: from}}
		newPrivateState(&resp.Private)
		if diags := common.SetClickHouseUnconfirmed(ctx, resp.Private, unconfirmed); diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}
		r.Update(ctx, resource.UpdateRequest{
			Config:  tfsdk.Config{Schema: cfg.Schema, Raw: plan},
			Plan:    tfsdk.Plan{Schema: cfg.Schema, Raw: plan},
			State:   tfsdk.State{Schema: cfg.Schema, Raw: from},
			Private: resp.Private,
		}, &resp)
		return resp, &sent
	}
	update := func(t *testing.T, liveClusters, mutation string) resource.UpdateResponse {
		resp, _ := updateFrom(t, prior, common.ClickHouseNames{}, liveClusters, mutation)
		return resp
	}
	unconfirmed := func(t *testing.T, resp resource.UpdateResponse) common.ClickHouseNames {
		t.Helper()
		names, diags := common.GetClickHouseUnconfirmed(ctx, resp.Private)
		if diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}
		return names
	}
	applied := `{"data":{"updateAWSEnv":{"specRevision":2,"spec":{"clickHouseClusters":[{"name":"ch"},{"name":"new"}],"clickHouseKeepers":[{"name":"keeper"}]}}}}`
	keys := func(t *testing.T, s tfsdk.State, attribute string) []string {
		t.Helper()
		var m types.Map
		if diags := s.GetAttribute(ctx, path.Root(attribute), &m); diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}
		return common.SortedKeys(m.Elements())
	}
	assertRecorded := func(t *testing.T, resp resource.UpdateResponse) {
		t.Helper()
		if !resp.Diagnostics.HasError() {
			t.Fatal("expected the update to fail")
		}
		if got := keys(t, resp.State, "clickhouse_clusters"); !slices.Equal(got, []string{"ch", "new"}) {
			t.Errorf("expected the added cluster recorded next to the prior one, got %v", got)
		}
		if got := keys(t, resp.State, "clickhouse_keepers"); !slices.Equal(got, []string{"keeper"}) {
			t.Errorf("expected the added keeper recorded, got %v", got)
		}
		if !resp.State.Raw.IsFullyKnown() {
			t.Error("recorded state must not hold unknown values")
		}
	}

	t.Run("the request fails in transit", func(t *testing.T) {
		resp := update(t, `[{"name":"ch"}]`, "")
		assertRecorded(t, resp)
		if got := unconfirmed(t, resp); !slices.Equal(got.Clusters, []string{"new"}) || !slices.Equal(got.Keepers, []string{"keeper"}) {
			t.Errorf("expected the added entries marked unconfirmed, got %+v", got)
		}
	})

	t.Run("the next update resends what a failed one recorded, even without a refresh", func(t *testing.T) {
		failed := update(t, `[{"name":"ch"}]`, "")
		resp, sent := updateFrom(t, failed.State.Raw, unconfirmed(t, failed), `[{"name":"ch"}]`, applied)
		if resp.Diagnostics.HasError() {
			t.Fatalf("errored: %v", resp.Diagnostics.Errors())
		}
		for _, name := range []string{"new", "keeper"} {
			if !strings.Contains(*sent, fmt.Sprintf(`"name":%q`, name)) {
				t.Errorf("expected %s resent, got %s", name, *sent)
			}
		}
		if strings.Contains(*sent, `"name":"ch"`) {
			t.Errorf("an unchanged cluster the API holds must not be resent, got %s", *sent)
		}
		if got := unconfirmed(t, resp); !got.IsEmpty() {
			t.Errorf("a successful update must clear the marker, got %+v", got)
		}
	})

	t.Run("the request succeeds but mapping the response fails", func(t *testing.T) {
		overflowing := `{"name":"new","quotas":[{"name":"q","intervals":[{"duration":3600,"readRows":18446744073709551615}]}]}`
		resp := update(t, `[{"name":"ch"}]`,
			`{"data":{"updateAWSEnv":{"specRevision":2,"spec":{"clickHouseClusters":[{"name":"ch"},`+overflowing+`],"clickHouseKeepers":[{"name":"keeper"}]}}}}`)
		assertRecorded(t, resp)
		if got := unconfirmed(t, resp); !got.IsEmpty() {
			t.Errorf("an answered request created its entries, so none are unconfirmed, got %+v", got)
		}
		var quotas types.Map
		if diags := resp.State.GetAttribute(ctx, path.Root("clickhouse_clusters").AtMapKey("new").AtName("quotas"), &quotas); diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}
		if !quotas.IsNull() {
			t.Errorf("the planned cluster must be recorded, not the response that failed to map, got quotas %v", quotas)
		}
	})

	t.Run("a refused request keeps the prior state", func(t *testing.T) {
		earlier := common.ClickHouseNames{Clusters: []string{"ch"}}
		resp, _ := updateFrom(t, prior, earlier, `[{"name":"ch"}]`, `{"errors":[{"message":"invalid instance type","path":["updateAWSEnv"]}],"data":null}`)
		if !resp.Diagnostics.HasError() {
			t.Fatal("expected the refusal to fail the update")
		}
		if !resp.State.Raw.Equal(prior) {
			t.Errorf("a refused request created nothing and must not be recorded, got %v", resp.State.Raw)
		}
		if got := unconfirmed(t, resp); !slices.Equal(got.Clusters, earlier.Clusters) || len(got.Keepers) != 0 {
			t.Errorf("a refused request settles nothing, so the earlier marker must stay as it was, got %+v", got)
		}
	})

	t.Run("a collision rejected before sending keeps the prior state", func(t *testing.T) {
		resp := update(t, `[{"name":"ch"},{"name":"new"}]`, "")
		if !resp.Diagnostics.HasError() {
			t.Fatal("expected the collision to fail the update")
		}
		if !resp.State.Raw.Equal(prior) {
			t.Errorf("an unmanaged cluster must not be recorded, got %v", resp.State.Raw)
		}
	})
}

func TestReadDefaultsAllowClickHouseDataLossInOlderStates(t *testing.T) {
	ctx := context.Background()
	cfg := awsSchema(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":{"awsEnv":{"name":"env","spec":{}}}}`)
	}))
	t.Cleanup(srv.Close)
	r := newAWSResource(sdk.NewClient(srv.Client(), srv.URL, nil))

	old := tfsdk.State{Schema: cfg.Schema, Raw: buildConfig(t, cfg, map[string]func(tftypes.Type) tftypes.Value{
		"name": func(at tftypes.Type) tftypes.Value { return tftypes.NewValue(at, "env") },
	})}
	read := resource.ReadResponse{State: old}
	newPrivateState(&read.Private)
	r.Read(ctx, resource.ReadRequest{State: old, Private: read.Private}, &read)
	if read.Diagnostics.HasError() {
		t.Fatalf("read failed: %v", read.Diagnostics)
	}

	var allow types.Bool
	read.Diagnostics.Append(read.State.GetAttribute(ctx, path.Root("allow_clickhouse_data_loss"), &allow)...)
	if allow.IsNull() || allow.ValueBool() {
		t.Errorf("expected false, so upgrading the provider plans no change, got %v", allow)
	}
}

func TestValidateClickHouseUpdateRefusesStaleEnv(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":{"awsEnv":{"name":"env","specRevision":200,"spec":{
			"clickHouseClusters":[{"name":"ch1","keeper":"keeper","connectivity":{"sourceIPRanges":["192.0.2.0/24"],"hostnameAliases":[]}}],
			"clickHouseKeepers":[{"name":"keeper"}]
		}}}}`)
	}))
	t.Cleanup(srv.Close)
	r := newAWSResource(sdk.NewClient(srv.Client(), srv.URL, nil))

	prior := map[string]AWSEnvClickHouseClusterModel{"ch1": minimalClusterModel()}
	added := map[string]AWSEnvClickHouseClusterModel{"ch1": minimalClusterModel(), "ch2": minimalClusterModel()}
	keepers := map[string]AWSEnvClickHouseKeeperModel{"keeper": {}}

	cases := []struct {
		name          string
		priorRevision types.Int64
		patched       bool
		planned       map[string]AWSEnvClickHouseClusterModel
		wantStale     bool
		wantRequests  int32
	}{
		{name: "a current env is read once for all checks", priorRevision: types.Int64Value(200), patched: true, planned: added, wantRequests: 1},
		{name: "an env changed since the refresh is refused", priorRevision: types.Int64Value(100), patched: true, planned: added, wantStale: true, wantRequests: 1},
		{name: "an update without a ClickHouse patch is not checked", priorRevision: types.Int64Value(100), planned: prior},
		{name: "a state without a revision is not refused", priorRevision: types.Int64Null(), patched: true, planned: added, wantRequests: 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			requests.Store(0)
			diags := common.ValidateClickHouseUpdate(context.Background(), "env", types.BoolValue(false), c.priorRevision, c.patched,
				prior, c.planned, keepers, keepers, r.readEnvClickHouse)

			if c.wantStale {
				if len(diags.Errors()) != 1 || !strings.Contains(diags.Errors()[0].Detail(), "spec revision 100, now 200") {
					t.Errorf("expected only the stale env error naming both revisions, got %v", diags)
				}
			} else if diags.HasError() {
				t.Errorf("unexpected diags: %v", diags)
			}
			if got := requests.Load(); got != c.wantRequests {
				t.Errorf("expected %d env reads, got %d", c.wantRequests, got)
			}
		})
	}

	t.Run("a change in the same revision requires a new plan", func(t *testing.T) {
		requests.Store(0)
		cluster := minimalClusterModel()
		cluster.Connectivity = &common.ClickHouseConnectivityModel{
			SourceIPRanges:  types.SetValueMust(types.StringType, []attr.Value{}),
			HostnameAliases: types.SetValueMust(types.StringType, []attr.Value{}),
		}
		clusters := map[string]AWSEnvClickHouseClusterModel{"ch1": cluster}
		diags := common.ValidateClickHouseUpdate(t.Context(), "env", types.BoolValue(false), types.Int64Value(200), true,
			clusters, clusters, keepers, keepers, r.readEnvClickHouse)
		require.Len(t, diags.Errors(), 1)
		require.Equal(t, "ClickHouse Connectivity Changed Since Plan", diags.Errors()[0].Summary())
		require.EqualValues(t, 1, requests.Load())
	})
}

func TestClickHouseBackupRoundTrip(t *testing.T) {
	ctx := context.Background()
	cluster := minimalClusterModel()
	cluster.Backup = &common.ClickHouseBackupModel{Enabled: types.BoolValue(false)}

	input, diags := clickHouseClustersToSDK(ctx, map[string]AWSEnvClickHouseClusterModel{"ch": cluster})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if input[0].Backup == nil || input[0].Backup.Enabled {
		t.Errorf("expected backups disabled to be sent, got %#v", input[0].Backup)
	}

	cluster.Backup = nil
	if input, _ := clickHouseClustersToSDK(ctx, map[string]AWSEnvClickHouseClusterModel{"ch": cluster}); input[0].Backup != nil {
		t.Errorf("an omitted backup must not be sent, got %#v", input[0].Backup)
	}

	got := clickHouseClusterToModel(AWSEnvClickHouseClusterModel{}, &sdk.AWSEnvSpecFragment_ClickHouseClusters{
		Name:   "ch",
		Backup: sdk.AWSEnvSpecFragment_ClickHouseClusters_Backup{Enabled: true},
	})
	if got.Backup == nil || !got.Backup.Enabled.ValueBool() {
		t.Errorf("expected backups read as enabled, got %#v", got.Backup)
	}
}

func TestClickHouseConnectivityRoundTrip(t *testing.T) {
	spec := minimalClusterFragment("ch")
	spec.Connectivity = sdk.AWSEnvSpecFragment_ClickHouseClusters_Connectivity{
		SourceIPRanges:  []string{"203.0.113.0/24"},
		HostnameAliases: []string{"alias"},
	}
	cluster := clickHouseClusterToModel(AWSEnvClickHouseClusterModel{}, spec)
	input, diags := clickHouseClustersToSDK(t.Context(), map[string]AWSEnvClickHouseClusterModel{"ch": cluster})
	require.Empty(t, diags)
	require.Len(t, input, 1)
	c := input[0].Connectivity
	require.NotNil(t, c)
	require.Equal(t, spec.Connectivity.SourceIPRanges, c.SourceIPRanges.Value())
	require.Equal(t, spec.Connectivity.HostnameAliases, c.HostnameAliases.Value())
}

func TestClickHouseConnectivityPatch(t *testing.T) {
	first, second := types.StringValue("192.0.2.0/24"), types.StringValue("203.0.113.8")
	connectivity := common.ClickHouseConnectivityModel{
		SourceIPRanges:  types.SetValueMust(types.StringType, []attr.Value{first, second}),
		HostnameAliases: types.SetValueMust(types.StringType, []attr.Value{}),
	}
	env := func(disk int64, c common.ClickHouseConnectivityModel) AWSEnvModel {
		cluster := minimalClusterModel()
		cluster.Disk.SizeGiB = types.Int64Value(disk)
		cluster.Connectivity = &c
		return AWSEnvModel{ClickHouseClusters: map[string]AWSEnvClickHouseClusterModel{"ch": cluster}}
	}
	prior := env(100, connectivity)
	patch := func(planned AWSEnvModel) *sdk.AWSEnvClickHouseClustersPatchInput {
		t.Helper()
		_, update, diags := planned.toSDK(t.Context(), &prior, common.ClickHouseNames{})
		require.Empty(t, diags)
		return update.Spec.ClickHouseClustersPatch
	}

	connectivity.SourceIPRanges = types.SetValueMust(types.StringType, []attr.Value{second, first})
	require.Nil(t, patch(env(100, connectivity)))
	resize := patch(env(200, connectivity))
	require.NotNil(t, resize)
	require.Len(t, resize.Replace, 1)
	require.Nil(t, resize.Replace[0].Connectivity)

	connectivity.HostnameAliases = types.SetValueMust(types.StringType, []attr.Value{types.StringValue("alias")})
	aliased := patch(env(100, connectivity))
	require.NotNil(t, aliased)
	require.Len(t, aliased.Replace, 1)
	require.Equal(t, &sdk.AWSEnvClickHouseConnectivitySpecInput{HostnameAliases: graphql.OmittableOf([]string{"alias"})}, aliased.Replace[0].Connectivity)

	connectivity.HostnameAliases = types.SetValueMust(types.StringType, []attr.Value{})
	connectivity.SourceIPRanges = types.SetValueMust(types.StringType, []attr.Value{})
	clearRanges := patch(env(100, connectivity))
	require.NotNil(t, clearRanges)
	require.Len(t, clearRanges.Replace, 1)
	c := clearRanges.Replace[0].Connectivity
	require.NotNil(t, c)
	require.Equal(t, []string{}, c.SourceIPRanges.Value())
	require.False(t, c.HostnameAliases.IsSet())
}
