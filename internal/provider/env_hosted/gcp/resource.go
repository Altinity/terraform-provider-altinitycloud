package hosted_env

import (
	"context"
	"fmt"

	clientsupport "github.com/altinity/terraform-provider-altinitycloud/internal/provider/common"
	common "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/common"
	"github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var _ resource.Resource = &GCPEnvHostedResource{}
var _ resource.ResourceWithConfigure = &GCPEnvHostedResource{}
var _ resource.ResourceWithImportState = &GCPEnvHostedResource{}
var _ resource.ResourceWithModifyPlan = &GCPEnvHostedResource{}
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

func (r *GCPEnvHostedResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	r.ImportStateWithClickHouse(ctx, req, resp)
}

func (r *GCPEnvHostedResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	r.EnvResourceBase.ModifyPlan(ctx, req, resp)
	if req.Plan.Raw.IsNull() || resp.Diagnostics.HasError() {
		return
	}
	common.ClickHouseModifyPlan[GCPEnvHostedClickHouseClusterModel, GCPEnvHostedClickHouseKeeperModel](ctx, req, resp, r.readEnvClickHouse)
}

func (r *GCPEnvHostedResource) readEnvClickHouse(ctx context.Context, envName string) (*common.ClickHouseLive, diag.Diagnostics) {
	var diags diag.Diagnostics
	current, err := r.Client.GetGCPEnvHosted(ctx, envName)
	if err != nil {
		clientsupport.AddClientError(&diags, fmt.Sprintf("Unable to read env %s to check the planned ClickHouse changes, got error: %s", envName, client.FormatError(err, envName)))
		return nil, diags
	}
	if current.GCPEnvHosted == nil || current.GCPEnvHosted.Spec == nil {
		return nil, diags
	}

	live := &common.ClickHouseLive{SpecRevision: current.GCPEnvHosted.SpecRevision, ClusterKeepers: map[string]string{}}
	for _, c := range current.GCPEnvHosted.Spec.ClickHouseClusters {
		if c != nil {
			live.ClusterKeepers[c.Name] = c.Keeper
		}
	}
	for _, k := range current.GCPEnvHosted.Spec.ClickHouseKeepers {
		if k != nil {
			live.Keepers = append(live.Keepers, k.Name)
		}
	}
	return live, diags
}

func (r *GCPEnvHostedResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	resp.Diagnostics.Append(common.ValidateDatadogConfig(ctx, req.Config)...)
}

func (r *GCPEnvHostedResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *GCPEnvHostedResourceModel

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

	// A state written before the attribute existed holds null, which the default would plan as a change.
	if data.AllowClickHouseDataLoss.IsNull() {
		data.AllowClickHouseDataLoss = types.BoolValue(false)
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

	imported, diags := common.GetClickHouseImport(ctx, req.Private)
	resp.Diagnostics.Append(diags...)
	data.ClickHouseClusters = common.SeedClickHouseImport(data.ClickHouseClusters, imported.Clusters)
	data.ClickHouseKeepers = common.SeedClickHouseImport(data.ClickHouseKeepers, imported.Keepers)

	resp.Diagnostics.Append(data.applySpec(ctx, apiResp.GCPEnvHosted.Name, apiResp.GCPEnvHosted.Spec, apiResp.GCPEnvHosted.SpecRevision)...)
	resp.Diagnostics.Append(common.ValidateClickHouseImport(envName, imported,
		common.SortedKeys(data.ClickHouseClusters), common.SortedKeys(data.ClickHouseKeepers))...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.Id = data.Name
	if !imported.IsEmpty() {
		resp.Diagnostics.Append(common.ClearClickHouseImport(ctx, resp.Private)...)
	}
	resp.Diagnostics.Append(common.ClearClickHouseUnconfirmed(ctx, resp.Private)...)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *GCPEnvHostedResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *GCPEnvHostedResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state *GCPEnvHostedResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	envName := data.Name.ValueString()
	tflog.Trace(ctx, "updating resource", map[string]interface{}{"name": envName})

	unconfirmed, diags := common.GetClickHouseUnconfirmed(ctx, req.Private)
	resp.Diagnostics.Append(diags...)
	_, sdkEnv, diags := data.toSDK(ctx, &state.GCPEnvHostedModel, unconfirmed)
	resp.Diagnostics.Append(diags...)
	patched := sdkEnv.Spec.ClickHouseClustersPatch != nil || sdkEnv.Spec.ClickHouseKeepersPatch != nil
	resp.Diagnostics.Append(common.ValidateClickHouseUpdate(ctx, envName, data.AllowClickHouseDataLoss, state.SpecRevision, patched,
		state.ClickHouseClusters, data.ClickHouseClusters, state.ClickHouseKeepers, data.ClickHouseKeepers, r.readEnvClickHouse)...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiResp, err := r.Client.UpdateGCPEnvHosted(ctx, sdkEnv)
	if err != nil {
		clientsupport.AddClientError(&resp.Diagnostics, fmt.Sprintf("Unable to update env %s, got error: %s", envName, client.FormatError(err, envName)))
		// A refused request created nothing, and recording it could claim a same-named console entry made before the refresh.
		if client.MayHaveApplied(err) {
			added, diags := common.RecordAddedClickHouseEntries(ctx, &resp.State, state.ClickHouseClusters, data.ClickHouseClusters, state.ClickHouseKeepers, data.ClickHouseKeepers)
			resp.Diagnostics.Append(diags...)
			resp.Diagnostics.Append(common.SetClickHouseUnconfirmed(ctx, resp.Private, unconfirmed.Union(added))...)
		}
		return
	}
	// The API answered, so everything the request sent now exists.
	resp.Diagnostics.Append(common.ClearClickHouseUnconfirmed(ctx, resp.Private)...)

	// Mapping overwrites these, and a failed mapping can leave values it could not represent.
	plannedClusters, plannedKeepers := data.ClickHouseClusters, data.ClickHouseKeepers

	resp.Diagnostics.Append(data.applySpec(ctx, envName, apiResp.UpdateGCPEnvHosted.Spec, apiResp.UpdateGCPEnvHosted.SpecRevision)...)
	if resp.Diagnostics.HasError() {
		_, diags := common.RecordAddedClickHouseEntries(ctx, &resp.State, state.ClickHouseClusters, plannedClusters, state.ClickHouseKeepers, plannedKeepers)
		resp.Diagnostics.Append(diags...)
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
