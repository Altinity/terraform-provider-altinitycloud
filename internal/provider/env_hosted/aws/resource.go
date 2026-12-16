package hosted_env

import (
	"context"
	"fmt"

	clientsupport "github.com/altinity/terraform-provider-altinitycloud/internal/provider/common"
	common "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/common"
	"github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var _ resource.Resource = &AWSEnvHostedResource{}
var _ resource.ResourceWithConfigure = &AWSEnvHostedResource{}
var _ resource.ResourceWithImportState = &AWSEnvHostedResource{}
var _ resource.ResourceWithModifyPlan = &AWSEnvHostedResource{}
var _ resource.ResourceWithValidateConfig = &AWSEnvHostedResource{}

func NewAWSEnvHostedResource() resource.Resource {
	return &AWSEnvHostedResource{}
}

type AWSEnvHostedResource struct {
	common.EnvResourceBase
}

func (r *AWSEnvHostedResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_env_aws_hosted"
}

func (r *AWSEnvHostedResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	r.ImportStateWithClickHouse(ctx, req, resp)
}

func (r *AWSEnvHostedResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	r.EnvResourceBase.ModifyPlan(ctx, req, resp)
	if req.Plan.Raw.IsNull() || resp.Diagnostics.HasError() {
		return
	}
	common.ClickHouseModifyPlan[AWSEnvHostedClickHouseClusterModel, AWSEnvHostedClickHouseKeeperModel](ctx, req, resp, r.readEnvClickHouse)
}

func (r *AWSEnvHostedResource) readEnvClickHouse(ctx context.Context, envName string) (*common.ClickHouseLive, diag.Diagnostics) {
	var diags diag.Diagnostics
	current, err := r.Client.GetAWSEnvHosted(ctx, envName)
	if err != nil {
		clientsupport.AddClientError(&diags, fmt.Sprintf("Unable to read env %s to check the planned ClickHouse changes, got error: %s", envName, client.FormatError(err, envName)))
		return nil, diags
	}
	if current.AWSEnvHosted == nil || current.AWSEnvHosted.Spec == nil {
		return nil, diags
	}

	spec := current.AWSEnvHosted.Spec
	return common.NewClickHouseLive(current.AWSEnvHosted.SpecRevision, spec.ClickHouseClusters, spec.ClickHouseKeepers,
		func(c *client.AWSEnvHostedSpecFragment_ClickHouseClusters) (string, string) { return c.Name, c.Keeper },
		func(k *client.AWSEnvHostedSpecFragment_ClickHouseKeepers) string { return k.Name },
	), diags
}

func (r *AWSEnvHostedResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	resp.Diagnostics.Append(common.ValidateDatadogConfig(ctx, req.Config)...)
}

func (r *AWSEnvHostedResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *AWSEnvHostedResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	envName := data.Name.ValueString()
	tflog.Trace(ctx, "creating resource", map[string]interface{}{"name": envName})

	sdkEnv, _, diags := data.toSDK(ctx, nil, common.ClickHouseNames{})
	resp.Diagnostics.Append(diags...)
	// User names unknown at plan time skip the ModifyPlan password check.
	resp.Diagnostics.Append(common.ValidateClickHouseUserPasswords(nil, data.ClickHouseClusters)...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiResp, err := r.Client.CreateAWSEnvHosted(ctx, sdkEnv)
	if err != nil {
		clientsupport.AddClientError(&resp.Diagnostics, fmt.Sprintf("Unable to create env %s, got error: %s", envName, client.FormatError(err, envName)))
		return
	}

	resp.Diagnostics.Append(data.applySpec(ctx, envName, apiResp.CreateAWSEnvHosted.Spec, apiResp.CreateAWSEnvHosted.SpecRevision)...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.Id = data.Name

	tflog.Trace(ctx, "created resource", map[string]interface{}{"name": envName})
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *AWSEnvHostedResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *AWSEnvHostedResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	envName := data.Name.ValueString()
	tflog.Trace(ctx, "getting environment", map[string]interface{}{"name": envName})

	apiResp, err := r.Client.GetAWSEnvHosted(ctx, envName)
	if err != nil {
		notFound, _ := client.IsNotFoundError(err)
		if notFound {
			tflog.Trace(ctx, "removing resource from state", map[string]interface{}{"name": envName})
			resp.State.RemoveResource(ctx)
		} else {
			clientsupport.AddClientError(&resp.Diagnostics, fmt.Sprintf("Unable to read env %s, got error: %s", envName, client.FormatError(err, envName)))
		}
		return
	}

	if apiResp.AWSEnvHosted == nil {
		tflog.Trace(ctx, "removing resource from state", map[string]interface{}{"name": envName})
		resp.State.RemoveResource(ctx)
		return
	}

	common.ReadClickHouse(ctx, req, resp, envName, data.clickHouse(), func() diag.Diagnostics {
		return data.applySpec(ctx, apiResp.AWSEnvHosted.Name, apiResp.AWSEnvHosted.Spec, apiResp.AWSEnvHosted.SpecRevision)
	})
	if resp.Diagnostics.HasError() {
		return
	}
	data.Id = data.Name

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *AWSEnvHostedResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *AWSEnvHostedResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state *AWSEnvHostedResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	envName := data.Name.ValueString()
	tflog.Trace(ctx, "updating resource", map[string]interface{}{"name": envName})

	var sdkEnv client.UpdateAWSEnvHostedInput
	var apiResp *client.UpdateAWSEnvHosted
	common.UpdateClickHouse(ctx, req, resp, envName, state.clickHouse(), data.clickHouse(), common.ClickHouseUpdateSteps{
		Build: func(unconfirmed common.ClickHouseNames) (bool, diag.Diagnostics) {
			var diags diag.Diagnostics
			_, sdkEnv, diags = data.toSDK(ctx, &state.AWSEnvHostedModel, unconfirmed)
			return sdkEnv.Spec.ClickHouseClustersPatch != nil || sdkEnv.Spec.ClickHouseKeepersPatch != nil, diags
		},
		Send: func() (err error) {
			apiResp, err = r.Client.UpdateAWSEnvHosted(ctx, sdkEnv)
			return err
		},
		Map: func() diag.Diagnostics {
			return data.applySpec(ctx, envName, apiResp.UpdateAWSEnvHosted.Spec, apiResp.UpdateAWSEnvHosted.SpecRevision)
		},
		ReadLive: r.readEnvClickHouse,
	})
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Trace(ctx, "updated resource", map[string]interface{}{"name": envName})
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *AWSEnvHostedResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *AWSEnvHostedResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	envName := data.Name.ValueString()
	envStatus, err := r.Client.GetAWSEnvHostedStatus(ctx, envName)
	if err != nil {
		notFound, _ := client.IsNotFoundError(err)
		if notFound {
			tflog.Trace(ctx, "deleted resource", map[string]interface{}{"name": envName})
		} else {
			clientsupport.AddClientError(&resp.Diagnostics, fmt.Sprintf("Unable to read env status %s, got error: %s", envName, err))
		}
		return
	}

	// A successful query still returns a null env when it is already gone.
	if envStatus.AWSEnvHosted == nil {
		tflog.Trace(ctx, "deleted resource", map[string]interface{}{"name": envName})
		return
	}

	resp.Diagnostics.Append(common.ValidateForceDestroy(envName, data.ForceDestroy.ValueBool())...)
	if resp.Diagnostics.HasError() {
		return
	}

	for _, statusErr := range envStatus.AWSEnvHosted.Status.Errors {
		resp.Diagnostics.Append(common.ValidateDisconnected(
			envName,
			string(statusErr.Code),
			envStatus.AWSEnvHosted.Status.AppliedSpecRevision,
			data.SkipDeprovisionOnDestroy.ValueBool(),
			data.AllowDeleteWhileDisconnected.ValueBool(),
		)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	apiResp, err := r.Client.DeleteAWSEnvHosted(ctx, client.DeleteAWSEnvHostedInput{
		Name:                 envName,
		Force:                data.SkipDeprovisionOnDestroy.ValueBoolPointer(),
		ForceDestroyClusters: data.ForceDestroyClusters.ValueBoolPointer(),
	})
	if err != nil {
		clientsupport.AddClientError(&resp.Diagnostics, common.FormatDeleteError(envName, err))
		return
	}

	deleteTimeout, diags := data.Timeouts.Delete(ctx, common.DeleteTimeout)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	common.WaitForDeletion(ctx, resp, envName, apiResp.DeleteAWSEnvHosted.PendingMfa,
		func(ctx context.Context, name string) (bool, error) {
			status, err := r.Client.GetAWSEnvHostedStatus(ctx, name)
			if err != nil {
				return false, err
			}
			if status.AWSEnvHosted == nil {
				return false, common.ErrEnvNotFound
			}
			return status.AWSEnvHosted.Status.PendingDelete, nil
		},
		deleteTimeout,
		common.MFATimeout,
	)
}
