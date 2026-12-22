package env

import (
	"context"
	"testing"

	common "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/common"
	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestGCPEnvModel_toSDK_MFA(t *testing.T) {
	tests := []struct {
		name string
		mfa  types.Bool
		want *bool
	}{
		{name: "null leaves the input unset so the API applies its own default", mfa: types.BoolNull()},
		{name: "true is sent", mfa: types.BoolValue(true), want: boolPtr(true)},
		{name: "false is sent rather than dropped", mfa: types.BoolValue(false), want: boolPtr(false)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			create, update, diags := GCPEnvModel{MFA: tt.mfa}.toSDK(context.Background(), nil, common.ClickHouseNames{})
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}

			assertMFAInput(t, "create", create.Spec.Mfa, tt.want)
			assertMFAInput(t, "update", update.Spec.Mfa, tt.want)
		})
	}
}

func TestGCPEnvModel_toModel_MFA(t *testing.T) {
	for _, want := range []bool{true, false} {
		var model GCPEnvModel
		if diags := model.toModel(sdk.GetGCPEnv_GCPEnv{Spec: &sdk.GCPEnvSpecFragment{Mfa: want}}); diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}

		if model.MFA.IsNull() || model.MFA.ValueBool() != want {
			t.Errorf("mfa = %v, want %v", model.MFA, want)
		}
	}
}

func assertMFAInput(t *testing.T, phase string, got, want *bool) {
	t.Helper()

	switch {
	case want == nil && got != nil:
		t.Errorf("%s mfa = %v, want unset", phase, *got)
	case want != nil && got == nil:
		t.Errorf("%s mfa unset, want %v", phase, *want)
	case want != nil && *got != *want:
		t.Errorf("%s mfa = %v, want %v", phase, *got, *want)
	}
}

func boolPtr(b bool) *bool { return &b }
