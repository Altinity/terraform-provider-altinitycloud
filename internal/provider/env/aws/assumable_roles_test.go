package env

import (
	"context"
	"reflect"
	"testing"

	common "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/common"
	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
)

func TestAWSEnvModel_RoundTripsAssumableRoles(t *testing.T) {
	spec := &sdk.AWSEnvSpecFragment{
		AssumableRoles: []*sdk.AWSEnvSpecFragment_AssumableRoles{{RoleArn: "arn:aws:iam::123456789012:role/a"}},
	}

	var model AWSEnvModel
	if diags := model.toModel(sdk.GetAWSEnv_AWSEnv{Spec: spec}); diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	create, update, diags := model.toSDK(context.Background(), nil, common.ClickHouseNames{})
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	want := []*sdk.AWSEnvAssumableRoleSpecInput{{RoleArn: "arn:aws:iam::123456789012:role/a"}}
	if !reflect.DeepEqual(create.Spec.AssumableRoles, want) {
		t.Errorf("create assumable roles = %v, want %v", create.Spec.AssumableRoles, want)
	}
	if !reflect.DeepEqual(update.Spec.AssumableRoles, want) {
		t.Errorf("update assumable roles = %v, want %v", update.Spec.AssumableRoles, want)
	}
}

func TestAWSEnvModel_EmptyAssumableRolesStayNull(t *testing.T) {
	spec := &sdk.AWSEnvSpecFragment{AssumableRoles: []*sdk.AWSEnvSpecFragment_AssumableRoles{}}

	var model AWSEnvModel
	if diags := model.toModel(sdk.GetAWSEnv_AWSEnv{Spec: spec}); diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if model.AssumableRoles != nil {
		t.Errorf("assumable roles = %#v, want nil", model.AssumableRoles)
	}
}
