package env

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/defaults"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// Read off the resource schema, so the checks cover what Terraform is actually served.
func clickHouseEntryAttributes(t *testing.T, name string) map[string]rschema.Attribute {
	t.Helper()
	resp := &resource.SchemaResponse{}
	(&AWSEnvResource{}).Schema(context.Background(), resource.SchemaRequest{}, resp)
	entries, ok := resp.Schema.Attributes[name].(rschema.MapNestedAttribute)
	if !ok {
		t.Fatalf("expected %s to be a map nested attribute, got %T", name, resp.Schema.Attributes[name])
	}
	return entries.NestedObject.Attributes
}

// Maps built with a filtering for expression can end up empty.
func TestClickHouseMapsAcceptEmpty(t *testing.T) {
	ctx := context.Background()
	resp := &resource.SchemaResponse{}
	(&AWSEnvResource{}).Schema(ctx, resource.SchemaRequest{}, resp)
	for _, name := range []string{"clickhouse_clusters", "clickhouse_keepers"} {
		entries, ok := resp.Schema.Attributes[name].(rschema.MapNestedAttribute)
		if !ok {
			t.Fatalf("expected %s to be a map nested attribute, got %T", name, resp.Schema.Attributes[name])
		}
		empty := types.MapValueMust(entries.NestedObject.Type(), map[string]attr.Value{})
		for _, v := range entries.Validators {
			validated := &validator.MapResponse{}
			v.ValidateMap(ctx, validator.MapRequest{Path: path.Root(name), ConfigValue: empty}, validated)
			if validated.Diagnostics.HasError() {
				t.Errorf("%s: expected {} to be accepted, got %v", name, validated.Diagnostics)
			}
		}
	}
}

// A null value has no API form: the setting would be sent without one.
func TestClickHouseSettingsRejectNullValuesAndEmptyNames(t *testing.T) {
	ctx := context.Background()
	cluster := clickHouseEntryAttributes(t, "clickhouse_clusters")
	profiles, ok := cluster["profiles"].(rschema.MapNestedAttribute)
	if !ok {
		t.Fatalf("expected profiles to be a map nested attribute, got %T", cluster["profiles"])
	}

	for name, a := range map[string]rschema.Attribute{"server_settings": cluster["server_settings"], "settings": profiles.NestedObject.Attributes["settings"]} {
		settings, ok := a.(rschema.MapAttribute)
		if !ok || !settings.ElementType.Equal(types.StringType) {
			t.Fatalf("expected %s to be a map of strings, got %T", name, a)
		}
		rejected := func(elements map[string]attr.Value) bool {
			var diags diag.Diagnostics
			for _, v := range settings.Validators {
				validated := &validator.MapResponse{}
				v.ValidateMap(ctx, validator.MapRequest{Path: path.Root(name), ConfigValue: types.MapValueMust(types.StringType, elements)}, validated)
				diags.Append(validated.Diagnostics...)
			}
			return diags.HasError()
		}

		if rejected(map[string]attr.Value{"logger/level": types.StringValue("debug"), "empty_value": types.StringValue(""), "unknown": types.StringUnknown()}) {
			t.Errorf("%s: expected set and unknown values to be accepted", name)
		}
		if !rejected(map[string]attr.Value{"max_threads": types.StringNull()}) {
			t.Errorf("%s: expected a null value to be rejected", name)
		}
		if !rejected(map[string]attr.Value{"": types.StringValue("1")}) {
			t.Errorf("%s: expected an empty setting name to be rejected", name)
		}
	}
}

// A cluster added to an existing env has state for the resource but not for the entry: computed values must stay unknown.
func TestClickHouseComputedStayUnknownForNewEntries(t *testing.T) {
	ctx := context.Background()
	state := tfsdk.State{Raw: tftypes.NewValue(tftypes.Object{}, map[string]tftypes.Value{})}

	var walk func(name string, attrs map[string]rschema.Attribute)
	walk = func(name string, attrs map[string]rschema.Attribute) {
		for n, a := range attrs {
			p := name + "." + n
			switch a := a.(type) {
			case rschema.StringAttribute:
				for _, m := range a.PlanModifiers {
					req := planmodifier.StringRequest{State: state, StateValue: types.StringNull(), PlanValue: types.StringUnknown(), ConfigValue: types.StringNull()}
					resp := &planmodifier.StringResponse{PlanValue: req.PlanValue}
					m.PlanModifyString(ctx, req, resp)
					if !resp.PlanValue.IsUnknown() {
						t.Errorf("%s: planned %s, want unknown", p, resp.PlanValue)
					}
				}
			case rschema.Int64Attribute:
				for _, m := range a.PlanModifiers {
					req := planmodifier.Int64Request{State: state, StateValue: types.Int64Null(), PlanValue: types.Int64Unknown(), ConfigValue: types.Int64Null()}
					resp := &planmodifier.Int64Response{PlanValue: req.PlanValue}
					m.PlanModifyInt64(ctx, req, resp)
					if !resp.PlanValue.IsUnknown() {
						t.Errorf("%s: planned %s, want unknown", p, resp.PlanValue)
					}
				}
			case rschema.BoolAttribute:
				for _, m := range a.PlanModifiers {
					req := planmodifier.BoolRequest{State: state, StateValue: types.BoolNull(), PlanValue: types.BoolUnknown(), ConfigValue: types.BoolNull()}
					resp := &planmodifier.BoolResponse{PlanValue: req.PlanValue}
					m.PlanModifyBool(ctx, req, resp)
					if !resp.PlanValue.IsUnknown() {
						t.Errorf("%s: planned %s, want unknown", p, resp.PlanValue)
					}
				}
			case rschema.ListAttribute:
				for _, m := range a.PlanModifiers {
					req := planmodifier.ListRequest{State: state, StateValue: types.ListNull(types.StringType), PlanValue: types.ListUnknown(types.StringType), ConfigValue: types.ListNull(types.StringType)}
					resp := &planmodifier.ListResponse{PlanValue: req.PlanValue}
					m.PlanModifyList(ctx, req, resp)
					if !resp.PlanValue.IsUnknown() {
						t.Errorf("%s: planned %s, want unknown", p, resp.PlanValue)
					}
				}
			case rschema.SingleNestedAttribute:
				walk(p, a.Attributes)
			case rschema.MapNestedAttribute:
				walk(p, a.NestedObject.Attributes)
			case rschema.ListNestedAttribute:
				walk(p, a.NestedObject.Attributes)
			}
		}
	}

	walk("clickhouse_clusters", clickHouseEntryAttributes(t, "clickhouse_clusters"))
	walk("clickhouse_keepers", clickHouseEntryAttributes(t, "clickhouse_keepers"))
}

// Optional+Computed without a Default keeps the old value when its line is removed; only backend-chosen values may do that.
func TestClickHouseOnlyBackendChosenValuesAreSticky(t *testing.T) {
	sticky := map[string]bool{
		"clickhouse_clusters.image":          true,
		"clickhouse_clusters.zones":          true,
		"clickhouse_keepers.zones":           true,
		"clickhouse_clusters.backup.enabled": true,
	}

	var walk func(name string, attrs map[string]rschema.Attribute)
	walk = func(name string, attrs map[string]rschema.Attribute) {
		for n, a := range attrs {
			p := name + "." + n
			switch a := a.(type) {
			case rschema.SingleNestedAttribute:
				walk(p, a.Attributes)
				continue
			case rschema.MapNestedAttribute:
				walk(p, a.NestedObject.Attributes)
				continue
			case rschema.ListNestedAttribute:
				walk(p, a.NestedObject.Attributes)
				continue
			}
			hasDefault := false
			switch a := a.(type) {
			case rschema.StringAttribute:
				hasDefault = a.Default != nil
			case rschema.Int64Attribute:
				hasDefault = a.Default != nil
			case rschema.BoolAttribute:
				hasDefault = a.Default != nil
			case rschema.ListAttribute:
				hasDefault = a.Default != nil
			case rschema.SetAttribute:
				hasDefault = a.Default != nil
			}
			if a.IsOptional() && a.IsComputed() && !hasDefault && !sticky[p] {
				t.Errorf("%s: removing it from config would keep the old value; add a Default or make it Optional only", p)
			}
		}
	}

	walk("clickhouse_clusters", clickHouseEntryAttributes(t, "clickhouse_clusters"))
	walk("clickhouse_keepers", clickHouseEntryAttributes(t, "clickhouse_keepers"))
}

func TestClickHouseEncValueIsSensitiveOnlyInTheResource(t *testing.T) {
	encValue := func(t *testing.T, cluster map[string]rschema.Attribute) rschema.StringAttribute {
		t.Helper()
		users, ok := cluster["users"].(rschema.MapNestedAttribute)
		if !ok {
			t.Fatalf("expected users to be a map nested attribute, got %T", cluster["users"])
		}
		password, ok := users.NestedObject.Attributes["password"].(rschema.SingleNestedAttribute)
		if !ok {
			t.Fatalf("expected password to be a single nested attribute, got %T", users.NestedObject.Attributes["password"])
		}
		attr, ok := password.Attributes["enc_value"].(rschema.StringAttribute)
		if !ok {
			t.Fatalf("expected enc_value to be a string attribute, got %T", password.Attributes["enc_value"])
		}
		return attr
	}

	if !encValue(t, clickHouseEntryAttributes(t, "clickhouse_clusters")).Sensitive {
		t.Error("the resource's enc_value holds the configured digest and must be sensitive")
	}

	resp := &datasource.SchemaResponse{}
	(&AWSEnvDataSource{}).Schema(context.Background(), datasource.SchemaRequest{}, resp)
	clusters, ok := resp.Schema.Attributes["clickhouse_clusters"].(rschema.MapNestedAttribute)
	if !ok {
		t.Fatalf("expected clickhouse_clusters to be a map nested attribute, got %T", resp.Schema.Attributes["clickhouse_clusters"])
	}
	if encValue(t, clusters.NestedObject.Attributes).Sensitive {
		t.Error("the data source's enc_value is always null and must not mark users sensitive")
	}
}

// Terraform plans an omitted Optional+Computed object as unknown, which a struct-pointer model cannot decode.
func TestClickHouseBackupPlanDecodesAndDefersToTheAPI(t *testing.T) {
	ctx := context.Background()
	backup, ok := clickHouseEntryAttributes(t, "clickhouse_clusters")["backup"].(rschema.SingleNestedAttribute)
	if !ok {
		t.Fatal("expected backup to be a single nested attribute")
	}
	objType, ok := backup.GetType().(types.ObjectType)
	if !ok {
		t.Fatalf("expected an object type, got %T", backup.GetType())
	}
	object := func(enabled types.Bool) types.Object {
		return types.ObjectValueMust(objType.AttrTypes, map[string]attr.Value{"enabled": enabled})
	}
	plan := func(state, config types.Object) types.Object {
		planned := config
		if config.IsNull() {
			planned = types.ObjectUnknown(objType.AttrTypes)
		}
		for _, m := range backup.PlanModifiers {
			resp := &planmodifier.ObjectResponse{PlanValue: planned}
			m.PlanModifyObject(ctx, planmodifier.ObjectRequest{StateValue: state, ConfigValue: config, PlanValue: planned}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected diags: %v", resp.Diagnostics)
			}
			planned = resp.PlanValue
		}
		return planned
	}

	none := types.ObjectNull(objType.AttrTypes)
	if got := plan(none, none); !got.Equal(object(types.BoolUnknown())) {
		t.Errorf("a new cluster without backup should leave enabled to the API, got %v", got)
	}
	if got := plan(object(types.BoolValue(false)), none); !got.Equal(object(types.BoolValue(false))) {
		t.Errorf("an existing cluster without backup should keep its setting, got %v", got)
	}
	if got := plan(object(types.BoolValue(false)), object(types.BoolValue(true))); !got.Equal(object(types.BoolValue(true))) {
		t.Errorf("a configured backup should be planned as configured, got %v", got)
	}

	resp := &resource.SchemaResponse{}
	(&AWSEnvResource{}).Schema(ctx, resource.SchemaRequest{}, resp)
	cluster := path.Root("clickhouse_clusters").AtMapKey("ch")
	tfPlan := tfsdk.Plan{Schema: resp.Schema, Raw: tftypes.NewValue(resp.Schema.Type().TerraformType(ctx), nil)}
	if diags := tfPlan.SetAttribute(ctx, cluster.AtName("node_type"), "m6i.large"); diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if diags := tfPlan.SetAttribute(ctx, cluster.AtName("backup"), plan(none, none)); diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	var model AWSEnvResourceModel
	if diags := tfPlan.Get(ctx, &model); diags.HasError() {
		t.Fatalf("a plan with an unknown backup.enabled must decode: %v", diags)
	}
	input, diags := clickHouseClustersToSDK(ctx, model.ClickHouseClusters)
	if diags.HasError() || len(input) != 1 {
		t.Fatalf("unexpected result %#v / %v", input, diags)
	}
	if input[0].Backup != nil {
		t.Errorf("an unknown backup must be left out so the API picks it, got %#v", input[0].Backup)
	}
}

// An omitted connection plans as its default, which must match the attribute's type and be sent in full.
func TestClickHouseConnectionDefaultDecodesAndIsSent(t *testing.T) {
	ctx := context.Background()
	connection, ok := clickHouseEntryAttributes(t, "clickhouse_clusters")["connection"].(rschema.SingleNestedAttribute)
	if !ok || connection.Default == nil {
		t.Fatal("expected connection to be a single nested attribute with a default")
	}
	resp := &defaults.ObjectResponse{}
	connection.Default.DefaultObject(ctx, defaults.ObjectRequest{}, resp)
	if !resp.PlanValue.Type(ctx).Equal(connection.GetType()) {
		t.Fatalf("default type %s does not match attribute type %s", resp.PlanValue.Type(ctx), connection.GetType())
	}

	schemaResp := &resource.SchemaResponse{}
	(&AWSEnvResource{}).Schema(ctx, resource.SchemaRequest{}, schemaResp)
	cluster := path.Root("clickhouse_clusters").AtMapKey("ch")
	plan := tfsdk.Plan{Schema: schemaResp.Schema, Raw: tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil)}
	if diags := plan.SetAttribute(ctx, cluster.AtName("node_type"), "m6i.large"); diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if diags := plan.SetAttribute(ctx, cluster.AtName("connection"), resp.PlanValue); diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	var model AWSEnvResourceModel
	if diags := plan.Get(ctx, &model); diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	input, diags := clickHouseClustersToSDK(ctx, model.ClickHouseClusters)
	if diags.HasError() || len(input) != 1 {
		t.Fatalf("unexpected result %#v / %v", input, diags)
	}
	c := input[0].Connection
	if c == nil || !c.SourceIPRanges.IsSet() || len(c.SourceIPRanges.Value()) != 0 || c.PublicEndpointEnabled == nil || !*c.PublicEndpointEnabled || c.ZoneAwarenessEnabled == nil || !*c.ZoneAwarenessEnabled {
		t.Errorf("expected the defaults to be sent in full, got %#v", c)
	}
}

// The SDK mapper would send a null range as "", which the API rejects at apply.
func TestClickHouseConnectionRejectsNullRanges(t *testing.T) {
	ctx := context.Background()
	connection, ok := clickHouseEntryAttributes(t, "clickhouse_clusters")["connection"].(rschema.SingleNestedAttribute)
	if !ok {
		t.Fatal("expected connection to be a single nested attribute")
	}
	ranges, ok := connection.Attributes["source_ip_ranges"].(rschema.SetAttribute)
	if !ok {
		t.Fatal("expected source_ip_ranges to be a set attribute")
	}
	value := types.SetValueMust(types.StringType, []attr.Value{types.StringNull()})
	validated := &validator.SetResponse{}
	for _, v := range ranges.Validators {
		v.ValidateSet(ctx, validator.SetRequest{Path: path.Root("source_ip_ranges"), ConfigValue: value}, validated)
	}
	if !validated.Diagnostics.HasError() {
		t.Error("expected a null range to be rejected")
	}
}
