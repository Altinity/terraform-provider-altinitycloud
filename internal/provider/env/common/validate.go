package env

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Reads only datadog: a full Config.Get panics on unknown nested struct-pointer attrs.
func ValidateDatadogConfig(ctx context.Context, config tfsdk.Config) diag.Diagnostics {
	var diags diag.Diagnostics

	var datadogObj types.Object
	diags.Append(config.GetAttribute(ctx, path.Root("datadog"), &datadogObj)...)
	if diags.HasError() || datadogObj.IsNull() || datadogObj.IsUnknown() {
		return diags
	}

	var datadog *DatadogModel
	diags.Append(config.GetAttribute(ctx, path.Root("datadog"), &datadog)...)
	if diags.HasError() {
		return diags
	}

	diags.Append(ValidateDatadog(datadog)...)
	return diags
}

// ValidateDatadog enforces that enc_api_key is provided when the Datadog agent
// is enabled. Unknown values are skipped: enc_api_key commonly references a
// secret resource whose value is not known until apply, so it can only be
// checked once resolved.
func ValidateDatadog(datadog *DatadogModel) diag.Diagnostics {
	var diags diag.Diagnostics
	if datadog == nil {
		return diags
	}

	if datadog.Enabled.IsNull() || datadog.Enabled.IsUnknown() || !datadog.Enabled.ValueBool() {
		return diags
	}

	if datadog.EncAPIKey.IsUnknown() {
		return diags
	}

	if datadog.EncAPIKey.IsNull() || datadog.EncAPIKey.ValueString() == "" {
		diags.AddAttributeError(
			path.Root("datadog").AtName("enc_api_key"),
			"Missing Datadog API key",
			"enc_api_key must be set when datadog.enabled is true.",
		)
	}

	return diags
}
