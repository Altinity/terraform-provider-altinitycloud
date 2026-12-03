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
		obj, ok := e.(types.Object)
		if !ok || obj.IsNull() || obj.IsUnknown() {
			continue
		}
		var model M
		diags.Append(obj.As(ctx, &model, lenient)...)
		models[k] = model
	}

	return models, diags
}

// Keys come from the plan map itself, so an entry whose value is still unknown is not taken for a removal.
func ClickHouseNamesRemoved[M any](prior map[string]M, planned types.Map) []string {
	if planned.IsUnknown() {
		return nil
	}

	var removed []string
	for _, name := range SortedKeys(prior) {
		if _, ok := planned.Elements()[name]; !ok {
			removed = append(removed, name)
		}
	}

	return removed
}

// Dropping an entry deletes the cluster and its data, so it takes the same opt-in as destroying the env with clusters.
func ValidateClickHouseRemovals(forceDestroyClusters types.Bool, clusters, keepers []string) diag.Diagnostics {
	var diags diag.Diagnostics
	if forceDestroyClusters.IsUnknown() || forceDestroyClusters.ValueBool() {
		return diags
	}

	for _, name := range clusters {
		diags.AddAttributeError(path.Root("clickhouse_clusters"), "ClickHouse Cluster Deletion Locked",
			fmt.Sprintf("Removing cluster %q deletes it and its data. Set force_destroy_clusters = true to allow it.", name))
	}
	for _, name := range keepers {
		diags.AddAttributeError(path.Root("clickhouse_keepers"), "ClickHouse Keeper Deletion Locked",
			fmt.Sprintf("Removing Keeper %q deletes it and its data. Set force_destroy_clusters = true to allow it.", name))
	}

	return diags
}
