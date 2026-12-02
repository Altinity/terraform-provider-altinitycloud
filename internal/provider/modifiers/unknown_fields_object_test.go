package modifiers

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestUnknownFieldsObject(t *testing.T) {
	t.Parallel()

	attrTypes := map[string]attr.Type{"enabled": types.BoolType}
	known := types.ObjectValueMust(attrTypes, map[string]attr.Value{"enabled": types.BoolValue(true)})
	unknownFields := types.ObjectValueMust(attrTypes, map[string]attr.Value{"enabled": types.BoolUnknown()})

	tests := map[string]struct {
		configValue types.Object
		planValue   types.Object
		expected    types.Object
	}{
		"config null and plan unknown gets unknown fields": {
			configValue: types.ObjectNull(attrTypes),
			planValue:   types.ObjectUnknown(attrTypes),
			expected:    unknownFields,
		},
		"config null and plan from state is kept": {
			configValue: types.ObjectNull(attrTypes),
			planValue:   known,
			expected:    known,
		},
		"config set is kept": {
			configValue: known,
			planValue:   known,
			expected:    known,
		},
		"config unknown stays unknown": {
			configValue: types.ObjectUnknown(attrTypes),
			planValue:   types.ObjectUnknown(attrTypes),
			expected:    types.ObjectUnknown(attrTypes),
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			req := planmodifier.ObjectRequest{ConfigValue: tc.configValue, PlanValue: tc.planValue}
			resp := &planmodifier.ObjectResponse{PlanValue: tc.planValue}

			UnknownFieldsObject().PlanModifyObject(context.Background(), req, resp)

			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
			if !resp.PlanValue.Equal(tc.expected) {
				t.Errorf("expected %s, got %s", tc.expected, resp.PlanValue)
			}
		})
	}
}
