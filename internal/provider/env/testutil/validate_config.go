package testutil

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

type ValidateConfigResource interface {
	Schema(context.Context, resource.SchemaRequest, *resource.SchemaResponse)
	ValidateConfig(context.Context, resource.ValidateConfigRequest, *resource.ValidateConfigResponse)
}

// Regression: an unknown nested struct-pointer attr must not crash ValidateConfig.
// nestedAttrs are object attributes held unknown both with datadog null and with datadog a known object.
func AssertValidateConfigToleratesUnknown(t *testing.T, r ValidateConfigResource, nestedAttrs ...string) {
	t.Helper()
	ctx := context.Background()

	sresp := &resource.SchemaResponse{}
	r.Schema(ctx, resource.SchemaRequest{}, sresp)
	schema := sresp.Schema

	objType, ok := schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("schema type is not a tftypes.Object")
	}

	validate := func(override map[string]tftypes.Value) diag.Diagnostics {
		vals := make(map[string]tftypes.Value, len(objType.AttributeTypes))
		for name, at := range objType.AttributeTypes {
			if v, ok := override[name]; ok {
				vals[name] = v
			} else {
				vals[name] = tftypes.NewValue(at, nil)
			}
		}
		resp := &resource.ValidateConfigResponse{}
		r.ValidateConfig(ctx, resource.ValidateConfigRequest{
			Config: tfsdk.Config{Schema: schema, Raw: tftypes.NewValue(objType, vals)},
		}, resp)
		return resp.Diagnostics
	}

	unknown := func(name string) tftypes.Value {
		at, ok := objType.AttributeTypes[name]
		if !ok {
			t.Fatalf("schema has no %q attribute", name)
		}
		return tftypes.NewValue(at, tftypes.UnknownValue)
	}

	datadog := func(enabled any) tftypes.Value {
		ot, ok := objType.AttributeTypes["datadog"].(tftypes.Object)
		if !ok {
			t.Fatal("schema has no datadog object attribute")
		}
		fields := make(map[string]tftypes.Value, len(ot.AttributeTypes))
		for name, ft := range ot.AttributeTypes {
			fields[name] = tftypes.NewValue(ft, nil)
		}
		fields["enabled"] = tftypes.NewValue(ot.AttributeTypes["enabled"], enabled)
		return tftypes.NewValue(ot, fields)
	}

	for _, attr := range nestedAttrs {
		t.Run(attr+" unknown, datadog null", func(t *testing.T) {
			if diags := validate(map[string]tftypes.Value{attr: unknown(attr)}); diags.HasError() {
				t.Fatalf("errored: %v", diags.Errors())
			}
		})

		t.Run(attr+" unknown while datadog is a known object", func(t *testing.T) {
			if diags := validate(map[string]tftypes.Value{attr: unknown(attr), "datadog": datadog(nil)}); diags.HasError() {
				t.Fatalf("errored: %v", diags.Errors())
			}
		})
	}

	t.Run("every attribute unknown", func(t *testing.T) {
		all := make(map[string]tftypes.Value, len(objType.AttributeTypes))
		for name := range objType.AttributeTypes {
			all[name] = unknown(name)
		}
		if diags := validate(all); diags.HasError() {
			t.Fatalf("errored: %v", diags.Errors())
		}
	})

	// Sanity: datadog validation still fires through the scoped read.
	t.Run("datadog enabled without api key still errors", func(t *testing.T) {
		if diags := validate(map[string]tftypes.Value{"datadog": datadog(true)}); !diags.HasError() {
			t.Fatal("expected validation error for enabled datadog without enc_api_key")
		}
	})
}
