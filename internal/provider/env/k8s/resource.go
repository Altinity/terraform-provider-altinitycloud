package env

import (
	"context"
	"fmt"

	clientsupport "github.com/altinity/terraform-provider-altinitycloud/internal/provider/common"
	common "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/common"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var _ resource.Resource = &K8SEnvResource{}
var _ resource.ResourceWithConfigure = &K8SEnvResource{}
var _ resource.ResourceWithImportState = &K8SEnvResource{}
var _ resource.ResourceWithValidateConfig = &K8SEnvResource{}

func NewK8SEnvResource() resource.Resource {
	return &K8SEnvResource{}
}

type K8SEnvResource struct {
	common.EnvResourceBase
}

func (r *K8SEnvResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_env_k8s"
}

func (r *K8SEnvResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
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

func (r *K8SEnvResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *K8SEnvResourceModel

	diags := req.Plan.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := data.Name.ValueString()
	tflog.Trace(ctx, "creating resource", map[string]interface{}{"name": name})

	sdkEnv, _, diags := data.toSDK(ctx)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	apiResp, err := r.Client.CreateK8SEnv(ctx, sdkEnv)

	if err != nil {
		clientsupport.AddClientError(&resp.Diagnostics, fmt.Sprintf("Unable to create env %s, got error: %s", name, client.FormatError(err, name)))
		return
	}

	// Reorder node groups  and zones to respect order in the user's configuration
	apiResp.CreateK8SEnv.Spec.NodeGroups, diags = reorderNodeGroups(ctx, data.NodeGroups, apiResp.CreateK8SEnv.Spec.NodeGroups)
	resp.Diagnostics.Append(diags...)
	data.Id = data.Name
	data.NodeGroups, diags = nodeGroupsToModel(apiResp.CreateK8SEnv.Spec.NodeGroups)
	resp.Diagnostics.Append(diags...)
	data.SpecRevision = types.Int64Value(apiResp.CreateK8SEnv.SpecRevision)
	diags = data.toModel(data.Name.ValueString(), apiResp.CreateK8SEnv.SpecRevision, *apiResp.CreateK8SEnv.Spec)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Trace(ctx, "created resource", map[string]interface{}{"name": name})
	diags = resp.State.Set(ctx, &data)
	resp.Diagnostics.Append(diags...)
}

func (r *K8SEnvResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *K8SEnvResourceModel

	diags := req.State.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	envName := data.Name.ValueString()
	tflog.Trace(ctx, "getting environment", map[string]interface{}{"name": envName})
	apiResp, err := r.Client.GetK8SEnv(ctx, envName)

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

	if apiResp.K8sEnv == nil {
		tflog.Trace(ctx, "removing resource from state", map[string]interface{}{"name": envName})
		resp.State.RemoveResource(ctx)
		return
	}

	// Reorder node groups  and zones to respect order in the user's configuration
	apiResp.K8sEnv.Spec.NodeGroups, diags = reorderNodeGroups(ctx, data.NodeGroups, apiResp.K8sEnv.Spec.NodeGroups)
	resp.Diagnostics.Append(diags...)
	diags = data.toModel(apiResp.K8sEnv.Name, apiResp.K8sEnv.SpecRevision, *apiResp.K8sEnv.Spec)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.Id = data.Name

	diags = resp.State.Set(ctx, &data)
	resp.Diagnostics.Append(diags...)
}

func (r *K8SEnvResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *K8SEnvResourceModel

	diags := req.Plan.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := data.Name.ValueString()
	tflog.Trace(ctx, "updating resource", map[string]interface{}{"name": name})

	_, sdkEnv, diags := data.toSDK(ctx)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	apiResp, err := r.Client.UpdateK8SEnv(ctx, sdkEnv)

	if err != nil {
		clientsupport.AddClientError(&resp.Diagnostics, fmt.Sprintf("Unable to update env %s, got error: %s", name, client.FormatError(err, name)))
		return
	}

	apiResp.UpdateK8SEnv.Spec.NodeGroups, diags = reorderNodeGroups(ctx, data.NodeGroups, apiResp.UpdateK8SEnv.Spec.NodeGroups)
	resp.Diagnostics.Append(diags...)
	diags = data.toModel(name, apiResp.UpdateK8SEnv.SpecRevision, *apiResp.UpdateK8SEnv.Spec)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Trace(ctx, "updated resource", map[string]interface{}{"name": name})
	diags = resp.State.Set(ctx, &data)
	resp.Diagnostics.Append(diags...)
}

func (r *K8SEnvResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *K8SEnvResourceModel

	diags := req.State.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	envName := data.Name.ValueString()
	envStatus, err := r.Client.GetK8SEnvStatus(ctx, envName)
	if err != nil {
		notFound, _ := client.IsNotFoundError(err)
		if notFound {
			tflog.Trace(ctx, "deleted resource", map[string]interface{}{"name": envName})
		} else {
			clientsupport.AddClientError(&resp.Diagnostics, fmt.Sprintf("Unable to read env status %s, got error: %s", envName, err))
		}
		return
	}

	if envStatus.K8sEnv == nil {
		tflog.Trace(ctx, "deleted resource", map[string]interface{}{"name": envName})
		return
	}

	resp.Diagnostics.Append(common.ValidateForceDestroy(envName, data.ForceDestroy.ValueBool())...)
	if resp.Diagnostics.HasError() {
		return
	}

	if len(envStatus.K8sEnv.Status.Errors) > 0 {
		for _, err := range envStatus.K8sEnv.Status.Errors {
			resp.Diagnostics.Append(common.ValidateDisconnected(
				envName,
				string(err.Code),
				envStatus.K8sEnv.Status.AppliedSpecRevision,
				data.SkipDeprovisionOnDestroy.ValueBool(),
				data.AllowDeleteWhileDisconnected.ValueBool(),
			)...)
			if resp.Diagnostics.HasError() {
				return
			}
		}
	}

	apiResp, err := r.Client.DeleteK8SEnv(ctx, client.DeleteK8SEnvInput{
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

	common.WaitForDeletion(ctx, resp, envName, apiResp.DeleteK8SEnv.PendingMfa,
		func(ctx context.Context, name string) (bool, error) {
			status, err := r.Client.GetK8SEnvStatus(ctx, name)
			if err != nil {
				return false, err
			}
			if status.K8sEnv == nil {
				return false, common.ErrEnvNotFound
			}
			return status.K8sEnv.Status.PendingDelete, nil
		},
		deleteTimeout,
		common.MFATimeout,
	)
}
