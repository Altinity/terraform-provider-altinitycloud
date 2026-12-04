package hosted_env

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestGetCIDRAttribute_KeepsStateValueOnUpdate(t *testing.T) {
	ctx := context.Background()
	state := types.StringValue("10.0.0.0/16")

	req := planmodifier.StringRequest{
		State:       tfsdk.State{Raw: tftypes.NewValue(tftypes.String, "existing")},
		StateValue:  state,
		PlanValue:   types.StringUnknown(),
		ConfigValue: types.StringNull(),
	}
	resp := &planmodifier.StringResponse{PlanValue: req.PlanValue}

	for _, modifier := range GetCIDRAttribute("cidr").PlanModifiers {
		modifier.PlanModifyString(ctx, req, resp)
	}

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	if !resp.PlanValue.Equal(state) {
		t.Errorf("planned cidr = %v, want state value %v", resp.PlanValue, state)
	}
}
