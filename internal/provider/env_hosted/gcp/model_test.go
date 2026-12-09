package hosted_env

import (
	"context"
	"reflect"
	"testing"

	common "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/common"
	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func stringList(values ...string) types.List {
	elements := make([]attr.Value, 0, len(values))
	for _, v := range values {
		elements = append(elements, types.StringValue(v))
	}
	list, _ := types.ListValue(types.StringType, elements)
	return list
}

func stringSet(values ...string) types.Set {
	elements := make([]attr.Value, 0, len(values))
	for _, v := range values {
		elements = append(elements, types.StringValue(v))
	}
	set, _ := types.SetValue(types.StringType, elements)
	return set
}

func firstString(t *testing.T, list types.List) string {
	t.Helper()
	var values []string
	if diags := list.ElementsAs(context.Background(), &values, false); diags.HasError() || len(values) == 0 {
		t.Fatalf("cannot read first element of %v", list)
	}
	return values[0]
}

func minimalModel() GCPEnvHostedModel {
	return GCPEnvHostedModel{
		Name:                    types.StringValue("dummy-env"),
		Region:                  types.StringValue("us-west1"),
		Zones:                   stringList("us-west1-a", "us-west1-b"),
		CustomDomains:           types.ListNull(types.StringType),
		PrivateServiceConsumers: types.ListNull(types.StringType),
		NodeGroups: []common.NodeGroupsModel{{
			NodeType:        types.StringValue("e2-standard-2"),
			CapacityPerZone: types.Int64Value(1),
			Zones:           types.ListNull(types.StringType),
			Reservations:    stringSet("SYSTEM"),
			Name:            types.StringNull(),
		}},
	}
}

func minimalSpec() *sdk.GCPEnvHostedSpecFragment {
	return &sdk.GCPEnvHostedSpecFragment{
		Region:        "us-west1",
		Cidr:          "10.0.0.0/16",
		Zones:         []string{"us-west1-a", "us-west1-b"},
		CustomDomains: []string{},
		NodeGroups: []*sdk.GCPEnvHostedSpecFragment_NodeGroups{{
			Name:            "e2-standard-2",
			NodeType:        "e2-standard-2",
			CapacityPerZone: 1,
			Zones:           []string{"us-west1-a", "us-west1-b"},
			Reservations:    []sdk.NodeReservation{sdk.NodeReservationSystem},
		}},
		MaintenanceWindows:        []*sdk.GCPEnvHostedSpecFragment_MaintenanceWindows{},
		PrivateServiceConsumers:   []string{},
		PrivateServiceConnections: []*sdk.GCPEnvHostedSpecFragment_PrivateServiceConnections{},
	}
}

func TestToSDK_MinimalConfigLeavesOptionalInputsUnset(t *testing.T) {
	create, update, diags := minimalModel().toSDK(context.Background(), nil, common.ClickHouseNames{})
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	if create.Spec.Region != "us-west1" {
		t.Errorf("region = %q, want us-west1", create.Spec.Region)
	}
	if got := create.Spec.Zones; len(got) != 2 {
		t.Errorf("zones = %v, want 2 entries", got)
	}
	if create.Spec.CustomDomains != nil || create.Spec.PrivateServiceConsumers != nil || create.Spec.PrivateServiceConnections != nil {
		t.Errorf("custom_domains/consumers/connections = %v/%v/%v, want nil", create.Spec.CustomDomains, create.Spec.PrivateServiceConsumers, create.Spec.PrivateServiceConnections)
	}
	if create.Spec.LoadBalancers != nil || create.Spec.MetricsEndpoint != nil || create.Spec.Datadog != nil {
		t.Errorf("load_balancers/metrics_endpoint/datadog = %v/%v/%v, want nil", create.Spec.LoadBalancers, create.Spec.MetricsEndpoint, create.Spec.Datadog)
	}
	if create.Spec.NodeGroups[0].Zones != nil {
		t.Errorf("node group zones = %v, want nil", create.Spec.NodeGroups[0].Zones)
	}
	if update.UpdateStrategy == nil || *update.UpdateStrategy != sdk.UpdateStrategyReplace {
		t.Errorf("update strategy = %v, want REPLACE", update.UpdateStrategy)
	}
}

func TestToSDK_SendsPrivateServiceSettings(t *testing.T) {
	model := minimalModel()
	model.PrivateServiceConsumers = stringList("project1", "project2=5")
	model.PrivateServiceConnections = []PrivateServiceConnectionModel{
		{Name: types.StringValue("db"), Target: types.StringValue("projects/p/regions/us-west1/serviceAttachments/db")},
	}

	create, update, diags := model.toSDK(context.Background(), nil, common.ClickHouseNames{})
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	wantConsumers := []string{"project1", "project2=5"}
	wantConnections := []*sdk.GCPEnvHostedPrivateServiceConnectionSpecInput{
		{Name: "db", Target: "projects/p/regions/us-west1/serviceAttachments/db"},
	}
	for phase, got := range map[string][]string{"create": create.Spec.PrivateServiceConsumers, "update": update.Spec.PrivateServiceConsumers} {
		if !reflect.DeepEqual(got, wantConsumers) {
			t.Errorf("%s consumers = %v, want %v", phase, got, wantConsumers)
		}
	}
	if !reflect.DeepEqual(create.Spec.PrivateServiceConnections, wantConnections) || !reflect.DeepEqual(update.Spec.PrivateServiceConnections, wantConnections) {
		t.Errorf("connections = %v / %v, want %v", create.Spec.PrivateServiceConnections, update.Spec.PrivateServiceConnections, wantConnections)
	}
}

func TestApplySpec_MinimalConfigKeepsOmittedAttributesNull(t *testing.T) {
	model := minimalModel()

	if diags := model.applySpec(context.Background(), "dummy-env", minimalSpec(), 7); diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	if !model.CustomDomains.IsNull() {
		t.Errorf("custom_domains = %v, want null", model.CustomDomains)
	}
	if !model.PrivateServiceConsumers.IsNull() {
		t.Errorf("private_service_consumers = %v, want null", model.PrivateServiceConsumers)
	}
	if model.PrivateServiceConnections != nil {
		t.Errorf("private_service_connections = %#v, want nil", model.PrivateServiceConnections)
	}
	if model.MaintenanceWindows != nil {
		t.Errorf("maintenance_windows = %v, want nil", model.MaintenanceWindows)
	}
	if model.MetricsEndpoint != nil || model.Datadog != nil {
		t.Errorf("metrics_endpoint/datadog = %v/%v, want nil when disabled and unconfigured", model.MetricsEndpoint, model.Datadog)
	}
	if model.CIDR.ValueString() != "10.0.0.0/16" {
		t.Errorf("cidr = %q, want 10.0.0.0/16", model.CIDR.ValueString())
	}
	if model.SpecRevision.ValueInt64() != 7 {
		t.Errorf("spec_revision = %d, want 7", model.SpecRevision.ValueInt64())
	}
}

func TestApplySpec_ImportSurfacesRemoteConsumersAndDomains(t *testing.T) {
	model := minimalModel()

	spec := minimalSpec()
	spec.PrivateServiceConsumers = []string{"project1"}
	spec.CustomDomains = []string{"example.com"}

	if diags := model.applySpec(context.Background(), "dummy-env", spec, 1); diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	if model.PrivateServiceConsumers.IsNull() || firstString(t, model.PrivateServiceConsumers) != "project1" {
		t.Errorf("private_service_consumers = %v, want [project1]", model.PrivateServiceConsumers)
	}
	if model.CustomDomains.IsNull() || firstString(t, model.CustomDomains) != "example.com" {
		t.Errorf("custom_domains = %v, want [example.com]", model.CustomDomains)
	}

	_, update, diags := model.toSDK(context.Background(), nil, common.ClickHouseNames{})
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if len(update.Spec.PrivateServiceConsumers) != 1 || len(update.Spec.CustomDomains) != 1 {
		t.Errorf("update consumers/domains = %v/%v, want remote values carried", update.Spec.PrivateServiceConsumers, update.Spec.CustomDomains)
	}
}

func TestApplySpec_RoundTripsPrivateServiceSettings(t *testing.T) {
	model := minimalModel()
	model.PrivateServiceConsumers = stringList("project2=5", "project1")
	model.PrivateServiceConnections = []PrivateServiceConnectionModel{
		{Name: types.StringValue("b"), Target: types.StringValue("tb")},
		{Name: types.StringValue("a"), Target: types.StringValue("ta")},
	}

	spec := minimalSpec()
	spec.PrivateServiceConsumers = []string{"project1", "project2=5"}
	spec.PrivateServiceConnections = []*sdk.GCPEnvHostedSpecFragment_PrivateServiceConnections{
		{Name: "a", Target: "ta"},
		{Name: "b", Target: "tb"},
	}

	if diags := model.applySpec(context.Background(), "dummy-env", spec, 1); diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	if got := firstString(t, model.PrivateServiceConsumers); got != "project2=5" {
		t.Errorf("private_service_consumers[0] = %q, want project2=5", got)
	}
	connections := map[string]string{}
	for _, c := range model.PrivateServiceConnections {
		connections[c.Name.ValueString()] = c.Target.ValueString()
	}
	if want := map[string]string{"a": "ta", "b": "tb"}; !reflect.DeepEqual(connections, want) {
		t.Errorf("private_service_connections = %v, want %v", connections, want)
	}
}

func TestApplySpec_ReordersNodeGroupsAndZonesToConfigOrder(t *testing.T) {
	model := minimalModel()
	model.Zones = stringList("us-west1-b", "us-west1-a")
	model.NodeGroups = []common.NodeGroupsModel{
		{NodeType: types.StringValue("e2-standard-4"), Zones: stringList("us-west1-b", "us-west1-a"), Reservations: stringSet("SYSTEM"), CapacityPerZone: types.Int64Value(1)},
		{NodeType: types.StringValue("e2-standard-2"), Zones: stringList("us-west1-a"), Reservations: stringSet("SYSTEM"), CapacityPerZone: types.Int64Value(1)},
	}

	spec := minimalSpec()
	spec.NodeGroups = []*sdk.GCPEnvHostedSpecFragment_NodeGroups{
		{Name: "e2-standard-2", NodeType: "e2-standard-2", CapacityPerZone: 1, Zones: []string{"us-west1-a"}},
		{Name: "e2-standard-4", NodeType: "e2-standard-4", CapacityPerZone: 1, Zones: []string{"us-west1-a", "us-west1-b"}},
	}

	if diags := model.applySpec(context.Background(), "dummy-env", spec, 1); diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	if got := model.NodeGroups[0].NodeType.ValueString(); got != "e2-standard-4" {
		t.Errorf("node_groups[0].node_type = %q, want e2-standard-4", got)
	}
	if got := firstString(t, model.NodeGroups[0].Zones); got != "us-west1-b" {
		t.Errorf("node_groups[0].zones[0] = %q, want us-west1-b", got)
	}
	if got := firstString(t, model.Zones); got != "us-west1-b" {
		t.Errorf("zones[0] = %q, want us-west1-b", got)
	}
}

func TestApplySpec_MissingSpecIsAnError(t *testing.T) {
	model := minimalModel()
	if diags := model.applySpec(context.Background(), "dummy-env", nil, 1); !diags.HasError() {
		t.Fatal("expected an error for a nil spec")
	}
}

func TestLoadBalancersRoundTrip(t *testing.T) {
	if got := loadBalancersToSDK(nil); got != nil {
		t.Errorf("nil load balancers = %v, want nil", got)
	}

	in := &LoadBalancersModel{Public: &PublicLoadBalancerModel{
		Enabled:        types.BoolValue(true),
		SourceIPRanges: []types.String{types.StringValue("0.0.0.0/0")},
	}}
	got := loadBalancersToSDK(in)
	if got.Public == nil || !*got.Public.Enabled || !reflect.DeepEqual(got.Public.SourceIPRanges, []string{"0.0.0.0/0"}) {
		t.Fatalf("public = %+v, want enabled with 0.0.0.0/0", got.Public)
	}

	model := loadBalancersToModel(sdk.GCPEnvHostedSpecFragment_LoadBalancers{
		Public: sdk.GCPEnvHostedSpecFragment_LoadBalancers_Public{Enabled: true, SourceIPRanges: []string{"0.0.0.0/0"}},
	})
	if !reflect.DeepEqual(model, in) {
		t.Errorf("model = %+v, want %+v", model, in)
	}
}

func TestToSDK_MFA(t *testing.T) {
	for _, tt := range []struct {
		name string
		mfa  types.Bool
		want *bool
	}{
		{name: "null leaves the input unset", mfa: types.BoolNull()},
		{name: "true is sent", mfa: types.BoolValue(true), want: boolPtr(true)},
		{name: "false is sent rather than dropped", mfa: types.BoolValue(false), want: boolPtr(false)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			create, update, diags := GCPEnvHostedModel{MFA: tt.mfa}.toSDK(context.Background(), nil, common.ClickHouseNames{})
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
			if !reflect.DeepEqual(create.Spec.Mfa, tt.want) || !reflect.DeepEqual(update.Spec.Mfa, tt.want) {
				t.Errorf("mfa = %v/%v, want %v", create.Spec.Mfa, update.Spec.Mfa, tt.want)
			}
		})
	}
}

func TestApplySpec_MFA(t *testing.T) {
	for _, want := range []bool{true, false} {
		model := minimalModel()
		spec := minimalSpec()
		spec.Mfa = want
		if diags := model.applySpec(context.Background(), "dummy-env", spec, 1); diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		if model.MFA.IsNull() || model.MFA.ValueBool() != want {
			t.Errorf("mfa = %v, want %v", model.MFA, want)
		}
	}
}

func boolPtr(b bool) *bool { return &b }
