package hosted_env

import (
	"context"

	common "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/common"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Null only for an empty API list on a null prior; remote values must surface (e.g. after import) or REPLACE wipes them unseen.
func OptionalListToModel(prior types.List, spec []string) (types.List, diag.Diagnostics) {
	if prior.IsNull() && len(spec) == 0 {
		return types.ListNull(types.StringType), nil
	}

	return common.ListToModel(spec)
}

func OptionalListToSDK(ctx context.Context, list types.List) ([]string, diag.Diagnostics) {
	if list.IsUnknown() || list.IsNull() {
		return nil, nil
	}

	var out []string
	diags := list.ElementsAs(ctx, &out, false)
	return out, diags
}

// The API only guarantees uniqueness on name; fall back to node_type while the computed name is still unknown.
func NodeGroupKey(ng NodeGroupsModel) string {
	return nodeGroupKey(ng.Name, ng.NodeType)
}

func ZonesNodeGroupKey(ng common.NodeGroupsModel) string {
	return nodeGroupKey(ng.Name, ng.NodeType)
}

func nodeGroupKey(name, nodeType types.String) string {
	if name.IsNull() || name.IsUnknown() || name.ValueString() == "" {
		return nodeType.ValueString()
	}

	return name.ValueString()
}
