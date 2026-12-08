package env

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// A plan can still hold unknown nested objects (disk = var.x), which a struct target refuses.
func ObjectsFromMap[M any](ctx context.Context, m types.Map) (map[string]M, diag.Diagnostics) {
	var diags diag.Diagnostics
	if m.IsNull() || m.IsUnknown() {
		return nil, diags
	}

	lenient := basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true}
	models := make(map[string]M, len(m.Elements()))
	for k, e := range m.Elements() {
		var model M
		// An entry whose value is still unknown keeps its name, or the plan checks take it for a removal.
		if obj, ok := e.(types.Object); ok && !obj.IsNull() && !obj.IsUnknown() {
			diags.Append(obj.As(ctx, &model, lenient)...)
		}
		models[k] = model
	}

	return models, diags
}

type ClickHouseDataLoss struct {
	Path   path.Path
	Detail string
}

func ClickHouseRemovalDataLoss(clusters, keepers []string) []ClickHouseDataLoss {
	var losses []ClickHouseDataLoss
	for _, name := range clusters {
		losses = append(losses, ClickHouseDataLoss{path.Root("clickhouse_clusters"), fmt.Sprintf("Removing cluster %q deletes it and its data.", name)})
	}
	for _, name := range keepers {
		losses = append(losses, ClickHouseDataLoss{path.Root("clickhouse_keepers"), fmt.Sprintf("Removing Keeper %q deletes it and its data.", name)})
	}
	return losses
}

// Allowed losses still warn: the flag tends to stay true long after the change it was set for.
func ValidateClickHouseDataLoss(allow types.Bool, losses []ClickHouseDataLoss) diag.Diagnostics {
	var diags diag.Diagnostics
	if allow.IsUnknown() {
		return diags
	}

	for _, l := range losses {
		if allow.ValueBool() {
			diags.AddAttributeWarning(l.Path, "ClickHouse Data Loss", l.Detail)
			continue
		}
		diags.AddAttributeError(l.Path, "ClickHouse Data Loss Not Allowed", l.Detail+" Set allow_clickhouse_data_loss = true to allow it.")
	}

	return diags
}
