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
	known := types.ObjectValueMust(attrTypes, map[string]attr.Value{"enabled": types.BoolValue(false)})
	unknownFields := types.ObjectValueMust(attrTypes, map[string]attr.Value{"enabled": types.BoolUnknown()})

	tests := map[string]struct {
		config, plan, want types.Object
	}{
		"an unconfigured object without prior state gets unknown fields": {
			config: types.ObjectNull(attrTypes), plan: types.ObjectUnknown(attrTypes), want: unknownFields,
		},
		"a configured object is kept": {
			config: known, plan: known, want: known,
		},
		"a plan already filled from state is kept": {
			config: types.ObjectNull(attrTypes), plan: known, want: known,
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			resp := &planmodifier.ObjectResponse{PlanValue: tc.plan}
			UnknownFieldsObject().PlanModifyObject(context.Background(), planmodifier.ObjectRequest{ConfigValue: tc.config, PlanValue: tc.plan}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
			if !resp.PlanValue.Equal(tc.want) {
				t.Errorf("expected %v, got %v", tc.want, resp.PlanValue)
			}
		})
	}
}
