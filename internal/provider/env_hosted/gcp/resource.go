package hosted_env

import (
	"context"
	"fmt"

	clientsupport "github.com/altinity/terraform-provider-altinitycloud/internal/provider/common"
	common "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/common"
	"github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var _ resource.Resource = &GCPEnvHostedResource{}
var _ resource.ResourceWithConfigure = &GCPEnvHostedResource{}
var _ resource.ResourceWithImportState = &GCPEnvHostedResource{}
var _ resource.ResourceWithValidateConfig = &GCPEnvHostedResource{}

func NewGCPEnvHostedResource() resource.Resource {
	return &GCPEnvHostedResource{}
}

type GCPEnvHostedResource struct {
	common.EnvResourceBase
}

func (r *GCPEnvHostedResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_env_gcp_hosted"
}

func (r *GCPEnvHostedResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	// Read only datadog: a full Config.Get panics on unknown nested struct-pointer attrs.
	var datadogObj types.Object
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("datadog"), &datadogObj)...)
	if resp.Diagnostics.HasError() || datadogObj.IsNull() || datadogObj.IsUnknown() {
		return
	}

	var datadog *common.DatadogModel
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("datadog"), &datadog)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(common.ValidateDatadog(datadog)...)
}

func (r *GCPEnvHostedResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *GCPEnvHostedResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	envName := data.Name.ValueString()
	tflog.Trace(ctx, "creating resource", map[string]interface{}{"name": envName})

	sdkEnv, _, diags := data.toSDK(ctx)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiResp, err := r.Client.CreateGCPEnvHosted(ctx, sdkEnv)
	if err != nil {
		clientsupport.AddClientError(&resp.Diagnostics, fmt.Sprintf("Unable to create env %s, got error: %s", envName, client.FormatError(err, envName)))
		return
	}

	resp.Diagnostics.Append(data.applySpec(ctx, envName, apiResp.CreateGCPEnvHosted.Spec, apiResp.CreateGCPEnvHosted.SpecRevision)...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.Id = data.Name

	tflog.Trace(ctx, "created resource", map[string]interface{}{"name": envName})
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *GCPEnvHostedResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *GCPEnvHostedResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	envName := data.Name.ValueString()
	tflog.Trace(ctx, "getting environment", map[string]interface{}{"name": envName})

	apiResp, err := r.Client.GetGCPEnvHosted(ctx, envName)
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

	if apiResp.GCPEnvHosted == nil {
		tflog.Trace(ctx, "removing resource from state", map[string]interface{}{"name": envName})
		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(data.applySpec(ctx, apiResp.GCPEnvHosted.Name, apiResp.GCPEnvHosted.Spec, apiResp.GCPEnvHosted.SpecRevision)...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.Id = data.Name

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *GCPEnvHostedResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *GCPEnvHostedResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	envName := data.Name.ValueString()
	tflog.Trace(ctx, "updating resource", map[string]interface{}{"name": envName})

	_, sdkEnv, diags := data.toSDK(ctx)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiResp, err := r.Client.UpdateGCPEnvHosted(ctx, sdkEnv)
	if err != nil {
		clientsupport.AddClientError(&resp.Diagnostics, fmt.Sprintf("Unable to update env %s, got error: %s", envName, client.FormatError(err, envName)))
		return
	}

	resp.Diagnostics.Append(data.applySpec(ctx, envName, apiResp.UpdateGCPEnvHosted.Spec, apiResp.UpdateGCPEnvHosted.SpecRevision)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Trace(ctx, "updated resource", map[string]interface{}{"name": envName})
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *GCPEnvHostedResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *GCPEnvHostedResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	envName := data.Name.ValueString()
	envStatus, err := r.Client.GetGCPEnvHostedStatus(ctx, envName)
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
	if envStatus.GCPEnvHosted == nil {
		tflog.Trace(ctx, "deleted resource", map[string]interface{}{"name": envName})
		return
	}

	resp.Diagnostics.Append(common.ValidateForceDestroy(envName, data.ForceDestroy.ValueBool())...)
	if resp.Diagnostics.HasError() {
		return
	}

	for _, statusErr := range envStatus.GCPEnvHosted.Status.Errors {
		resp.Diagnostics.Append(common.ValidateDisconnected(
			envName,
			string(statusErr.Code),
			envStatus.GCPEnvHosted.Status.AppliedSpecRevision,
			data.SkipDeprovisionOnDestroy.ValueBool(),
			data.AllowDeleteWhileDisconnected.ValueBool(),
		)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	apiResp, err := r.Client.DeleteGCPEnvHosted(ctx, client.DeleteGCPEnvHostedInput{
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

	common.WaitForDeletion(ctx, resp, envName, apiResp.DeleteGCPEnvHosted.PendingMfa,
		func(ctx context.Context, name string) (bool, error) {
			status, err := r.Client.GetGCPEnvHostedStatus(ctx, name)
			if err != nil {
				return false, err
			}
			if status.GCPEnvHosted == nil {
				return false, common.ErrEnvNotFound
			}
			return status.GCPEnvHosted.Status.PendingDelete, nil
		},
		deleteTimeout,
		common.MFATimeout,
	)
}
