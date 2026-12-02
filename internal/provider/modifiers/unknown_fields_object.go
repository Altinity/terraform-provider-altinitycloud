package modifiers

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var _ planmodifier.Object = unknownFieldsObjectModifier{}

// For server-chosen objects: a struct-pointer model can't decode an unknown object, but can decode a known one with unknown fields.
func UnknownFieldsObject() unknownFieldsObjectModifier {
	return unknownFieldsObjectModifier{}
}

type unknownFieldsObjectModifier struct{}

func (m unknownFieldsObjectModifier) Description(_ context.Context) string {
	return "If value is not configured and has no prior state, every field is known after apply."
}

func (m unknownFieldsObjectModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m unknownFieldsObjectModifier) PlanModifyObject(ctx context.Context, req planmodifier.ObjectRequest, resp *planmodifier.ObjectResponse) {
	if !req.ConfigValue.IsNull() || !resp.PlanValue.IsUnknown() {
		return
	}

	attrTypes := resp.PlanValue.AttributeTypes(ctx)
	values := make(map[string]attr.Value, len(attrTypes))
	for name, t := range attrTypes {
		v, err := t.ValueFromTerraform(ctx, tftypes.NewValue(t.TerraformType(ctx), tftypes.UnknownValue))
		if err != nil {
			resp.Diagnostics.AddAttributeError(req.Path, "Plan Modification Error", err.Error())
			return
		}
		values[name] = v
	}

	resp.PlanValue, resp.Diagnostics = types.ObjectValue(attrTypes, values)
}
