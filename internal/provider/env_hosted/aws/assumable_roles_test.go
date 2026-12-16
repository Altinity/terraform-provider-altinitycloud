package hosted_env

import (
	"context"
	"reflect"
	"testing"

	common "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/common"
	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
)

func TestAWSEnvHostedResourceModel_RoundTripsAssumableRoles(t *testing.T) {
	spec := &sdk.AWSEnvHostedSpecFragment{
		AssumableRoles: []*sdk.AWSEnvHostedSpecFragment_AssumableRoles{{RoleArn: "arn:aws:iam::123456789012:role/a"}},
	}

	var model AWSEnvHostedResourceModel
	if diags := model.applySpec(context.Background(), "dummy", spec, 1); diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	create, update, diags := model.toSDK(context.Background(), nil, common.ClickHouseNames{})
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	want := []*sdk.AWSEnvHostedAssumableRoleSpecInput{{RoleArn: "arn:aws:iam::123456789012:role/a"}}
	if !reflect.DeepEqual(create.Spec.AssumableRoles, want) {
		t.Errorf("create assumable roles = %v, want %v", create.Spec.AssumableRoles, want)
	}
	if !reflect.DeepEqual(update.Spec.AssumableRoles, want) {
		t.Errorf("update assumable roles = %v, want %v", update.Spec.AssumableRoles, want)
	}
}

func TestAWSEnvHostedResourceModel_EmptyAssumableRolesStayNull(t *testing.T) {
	spec := &sdk.AWSEnvHostedSpecFragment{AssumableRoles: []*sdk.AWSEnvHostedSpecFragment_AssumableRoles{}}

	var model AWSEnvHostedResourceModel
	if diags := model.applySpec(context.Background(), "dummy", spec, 1); diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if model.AssumableRoles != nil {
		t.Errorf("assumable roles = %#v, want nil", model.AssumableRoles)
	}
}
