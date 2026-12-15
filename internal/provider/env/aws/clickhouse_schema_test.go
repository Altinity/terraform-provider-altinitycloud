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
		"clickhouse_clusters.image": true,
		"clickhouse_clusters.zones": true,
		"clickhouse_keepers.zones":  true,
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
