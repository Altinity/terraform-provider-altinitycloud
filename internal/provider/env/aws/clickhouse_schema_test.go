package env

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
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
				attrTypes := objectAttrTypes(t, a)
				for _, m := range a.PlanModifiers {
					req := planmodifier.ObjectRequest{State: state, StateValue: types.ObjectNull(attrTypes), PlanValue: types.ObjectUnknown(attrTypes), ConfigValue: types.ObjectNull(attrTypes)}
					resp := &planmodifier.ObjectResponse{PlanValue: req.PlanValue}
					m.PlanModifyObject(ctx, req, resp)
					if resp.PlanValue.IsNull() {
						t.Errorf("%s: planned null, want unknown", p)
					}
					for n, v := range resp.PlanValue.Attributes() {
						if !v.IsUnknown() {
							t.Errorf("%s.%s: planned %s, want unknown", p, n, v)
						}
					}
				}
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

func backupEnabled(o types.Object) types.Bool {
	if o.IsNull() || o.IsUnknown() {
		return types.BoolNull()
	}
	enabled, _ := o.Attributes()["enabled"].(types.Bool)
	return enabled
}

func objectAttrTypes(t *testing.T, a rschema.SingleNestedAttribute) map[string]attr.Type {
	t.Helper()
	o, ok := a.GetType().(types.ObjectType)
	if !ok {
		t.Fatalf("expected an object type, got %T", a.GetType())
	}
	return o.AttrTypes
}

func planBackup(t *testing.T, state, config types.Object) types.Object {
	t.Helper()
	ctx := context.Background()
	a, ok := clickHouseEntryAttributes(t, "clickhouse_clusters")["backup"].(rschema.SingleNestedAttribute)
	if !ok {
		t.Fatal("expected backup to be a single nested attribute")
	}
	attrTypes := objectAttrTypes(t, a)

	// Terraform plans an Optional+Computed value as unknown where config leaves it null.
	plan := config
	if config.IsNull() {
		plan = types.ObjectUnknown(attrTypes)
	} else if attrs := config.Attributes(); attrs["enabled"].IsNull() {
		plan = types.ObjectValueMust(attrTypes, map[string]attr.Value{"enabled": types.BoolUnknown()})
	}

	// The framework runs the object's modifiers before its attributes'.
	for _, m := range a.PlanModifiers {
		resp := &planmodifier.ObjectResponse{PlanValue: plan}
		m.PlanModifyObject(ctx, planmodifier.ObjectRequest{StateValue: state, PlanValue: plan, ConfigValue: config}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
		}
		if resp.RequiresReplace {
			t.Fatal("backup must update in place")
		}
		plan = resp.PlanValue
	}

	if !plan.IsUnknown() && !plan.IsNull() {
		enabled, stateEnabled, configEnabled := backupEnabled(plan), backupEnabled(state), backupEnabled(config)
		enabledAttr, ok := a.Attributes["enabled"].(rschema.BoolAttribute)
		if !ok {
			t.Fatalf("expected a bool attribute, got %T", a.Attributes["enabled"])
		}
		for _, m := range enabledAttr.PlanModifiers {
			resp := &planmodifier.BoolResponse{PlanValue: enabled}
			m.PlanModifyBool(ctx, planmodifier.BoolRequest{StateValue: stateEnabled, PlanValue: enabled, ConfigValue: configEnabled}, resp)
			enabled = resp.PlanValue
		}
		plan = types.ObjectValueMust(attrTypes, map[string]attr.Value{"enabled": enabled})
	}

	return plan
}

func TestClickHouseBackupPlan(t *testing.T) {
	attrTypes := map[string]attr.Type{"enabled": types.BoolType}
	backup := func(v types.Bool) types.Object {
		return types.ObjectValueMust(attrTypes, map[string]attr.Value{"enabled": v})
	}
	null := types.ObjectNull(attrTypes)

	t.Run("new cluster without backup waits for the server default", func(t *testing.T) {
		if got, want := planBackup(t, null, null), backup(types.BoolUnknown()); !got.Equal(want) {
			t.Errorf("planned %s, want %s", got, want)
		}
	})

	t.Run("new cluster with an empty backup waits for the server default", func(t *testing.T) {
		if got, want := planBackup(t, null, backup(types.BoolNull())), backup(types.BoolUnknown()); !got.Equal(want) {
			t.Errorf("planned %s, want %s", got, want)
		}
	})

	t.Run("removing backup from config keeps the stored value", func(t *testing.T) {
		for _, stored := range []bool{true, false} {
			state := backup(types.BoolValue(stored))
			if got := planBackup(t, state, null); !got.Equal(state) {
				t.Errorf("planned %s, want no diff from %s", got, state)
			}
			if got := planBackup(t, state, backup(types.BoolNull())); !got.Equal(state) {
				t.Errorf("empty backup planned %s, want no diff from %s", got, state)
			}
		}
	})

	t.Run("toggling plans the new value", func(t *testing.T) {
		for _, stored := range []bool{true, false} {
			want := backup(types.BoolValue(!stored))
			if got := planBackup(t, backup(types.BoolValue(stored)), want); !got.Equal(want) {
				t.Errorf("planned %s, want %s", got, want)
			}
		}
	})
}

// Optional+Computed without a Default keeps the old value when its line is removed; only backend-chosen values may do that.
func TestClickHouseOnlyBackendChosenValuesAreSticky(t *testing.T) {
	sticky := map[string]bool{
		"clickhouse_clusters.image": true,
		"clickhouse_clusters.zones": true,
		"clickhouse_keepers.zones":  true,
		// The server default depends on the env, and an omitted backup input means keep.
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
