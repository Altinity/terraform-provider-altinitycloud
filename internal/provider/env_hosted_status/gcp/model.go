package hosted_env_status

import (
	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/datasource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type GCPEnvHostedStatusModel struct {
	Id                          types.String   `tfsdk:"id"`
	Name                        types.String   `tfsdk:"name"`
	WaitForAppliedSpecRevision  types.Int64    `tfsdk:"wait_for_applied_spec_revision"`
	AppliedSpecRevision         types.Int64    `tfsdk:"applied_spec_revision"`
	Verbose                     types.Bool     `tfsdk:"verbose"`
	PrivateServiceAttachmentURI types.String   `tfsdk:"private_service_attachment_uri"`
	PendingDelete               types.Bool     `tfsdk:"pending_delete"`
	Timeouts                    timeouts.Value `tfsdk:"timeouts"`
}

func (model *GCPEnvHostedStatusModel) toModel(env sdk.GetGCPEnvHostedStatus_GCPEnvHosted) {
	model.Name = types.StringValue(env.Name)
	model.AppliedSpecRevision = types.Int64Value(env.Status.AppliedSpecRevision)
	model.PrivateServiceAttachmentURI = types.StringNull()
	if env.Status.PrivateServiceAttachmentURI != "" {
		model.PrivateServiceAttachmentURI = types.StringValue(env.Status.PrivateServiceAttachmentURI)
	}
	model.PendingDelete = types.BoolValue(env.Status.PendingDelete)
}
