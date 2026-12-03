package env

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func k8sSchema(t *testing.T) tfsdk.Config {
	t.Helper()
	resp := &resource.SchemaResponse{}
	(&K8SEnvResource{}).Schema(context.Background(), resource.SchemaRequest{}, resp)
	return tfsdk.Config{Schema: resp.Schema}
}

// buildConfig: all attrs null except those in override.
func buildConfig(t *testing.T, cfg tfsdk.Config, override map[string]func(tftypes.Type) tftypes.Value) tftypes.Value {
	t.Helper()
	objType, ok := cfg.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatal("schema type is not a tftypes.Object")
	}
	vals := map[string]tftypes.Value{}
	for name, at := range objType.AttributeTypes {
		if fn, ok := override[name]; ok {
			vals[name] = fn(at)
		} else {
			vals[name] = tftypes.NewValue(at, nil)
		}
	}
	return tftypes.NewValue(objType, vals)
}

func runValidate(t *testing.T, raw tftypes.Value, cfg tfsdk.Config) *resource.ValidateConfigResponse {
	t.Helper()
	cfg.Raw = raw
	resp := &resource.ValidateConfigResponse{}
	(&K8SEnvResource{}).ValidateConfig(context.Background(), resource.ValidateConfigRequest{Config: cfg}, resp)
	return resp
}

func unknown(at tftypes.Type) tftypes.Value { return tftypes.NewValue(at, tftypes.UnknownValue) }

func datadogObject(t *testing.T, enabled any) func(tftypes.Type) tftypes.Value {
	return func(at tftypes.Type) tftypes.Value {
		ot, ok := at.(tftypes.Object)
		if !ok {
			t.Fatal("datadog attr is not a tftypes.Object")
		}
		fields := map[string]tftypes.Value{}
		for n, ft := range ot.AttributeTypes {
			fields[n] = tftypes.NewValue(ft, nil)
		}
		fields["enabled"] = tftypes.NewValue(ot.AttributeTypes["enabled"], enabled)
		return tftypes.NewValue(ot, fields)
	}
}

// Regression: an unknown nested struct-pointer attr must not crash ValidateConfig.
func TestK8SValidateConfigUnknownNestedAttrs(t *testing.T) {
	cfg := k8sSchema(t)

	t.Run("logs unknown, datadog null", func(t *testing.T) {
		raw := buildConfig(t, cfg, map[string]func(tftypes.Type) tftypes.Value{"logs": unknown})
		if resp := runValidate(t, raw, cfg); resp.Diagnostics.HasError() {
			t.Fatalf("errored: %v", resp.Diagnostics.Errors())
		}
	})

	t.Run("every attribute unknown", func(t *testing.T) {
		objType, ok := cfg.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
		if !ok {
			t.Fatal("schema type is not a tftypes.Object")
		}
		all := map[string]func(tftypes.Type) tftypes.Value{}
		for name := range objType.AttributeTypes {
			all[name] = unknown
		}
		if resp := runValidate(t, buildConfig(t, cfg, all), cfg); resp.Diagnostics.HasError() {
			t.Fatalf("errored: %v", resp.Diagnostics.Errors())
		}
	})

	t.Run("logs unknown while datadog is a known object", func(t *testing.T) {
		raw := buildConfig(t, cfg, map[string]func(tftypes.Type) tftypes.Value{
			"logs":    unknown,
			"datadog": datadogObject(t, nil),
		})
		if resp := runValidate(t, raw, cfg); resp.Diagnostics.HasError() {
			t.Fatalf("errored: %v", resp.Diagnostics.Errors())
		}
	})

	t.Run("datadog enabled without api key errors", func(t *testing.T) {
		raw := buildConfig(t, cfg, map[string]func(tftypes.Type) tftypes.Value{"datadog": datadogObject(t, true)})
		if resp := runValidate(t, raw, cfg); !resp.Diagnostics.HasError() {
			t.Fatal("expected validation error for enabled datadog without enc_api_key")
		}
	})
}
