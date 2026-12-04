package hosted_env_status

import (
	"testing"

	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
)

func TestGCPEnvHostedStatusModel_toModel(t *testing.T) {
	var model GCPEnvHostedStatusModel
	model.toModel(sdk.GetGCPEnvHostedStatus_GCPEnvHosted{
		Name:         "test-env",
		SpecRevision: 2,
		Status: sdk.GetGCPEnvHostedStatus_GCPEnvHosted_Status{
			AppliedSpecRevision:         2,
			PendingDelete:               true,
			PrivateServiceAttachmentURI: "projects/p/regions/us-west1/serviceAttachments/a",
		},
	})

	assert.Equal(t, types.StringValue("test-env"), model.Name)
	assert.Equal(t, types.Int64Value(2), model.AppliedSpecRevision)
	assert.Equal(t, types.BoolValue(true), model.PendingDelete)
	assert.Equal(t, types.StringValue("projects/p/regions/us-west1/serviceAttachments/a"), model.PrivateServiceAttachmentURI)
}

func TestGCPEnvHostedStatusModel_toModel_NoAttachmentIsNull(t *testing.T) {
	var model GCPEnvHostedStatusModel
	model.toModel(sdk.GetGCPEnvHostedStatus_GCPEnvHosted{Name: "test-env"})

	assert.True(t, model.PrivateServiceAttachmentURI.IsNull())
}
