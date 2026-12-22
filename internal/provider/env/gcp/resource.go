package env

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/types"

	clientsupport "github.com/altinity/terraform-provider-altinitycloud/internal/provider/common"
	common "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/common"
	"github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var _ resource.Resource = &GCPEnvResource{}
var _ resource.ResourceWithConfigure = &GCPEnvResource{}
var _ resource.ResourceWithImportState = &GCPEnvResource{}
var _ resource.ResourceWithModifyPlan = &GCPEnvResource{}
var _ resource.ResourceWithValidateConfig = &GCPEnvResource{}

func NewGCPEnvResource() resource.Resource {
	return &GCPEnvResource{}
}

type GCPEnvResource struct {
	common.EnvResourceBase
}

func (r *GCPEnvResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_env_gcp"
}

func (r *GCPEnvResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	r.ImportStateWithClickHouse(ctx, req, resp)
}

func (r *GCPEnvResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	r.EnvResourceBase.ModifyPlan(ctx, req, resp)
	if req.Plan.Raw.IsNull() || resp.Diagnostics.HasError() {
		return
	}
	common.ClickHouseModifyPlan[GCPEnvClickHouseClusterModel, GCPEnvClickHouseKeeperModel](ctx, req, resp, r.readEnvClickHouse)
}

func (r *GCPEnvResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	resp.Diagnostics.Append(common.ValidateDatadogConfig(ctx, req.Config)...)
}

func (r *GCPEnvResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *GCPEnvResourceModel

	diags := req.Plan.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := data.Name.ValueString()
	tflog.Trace(ctx, "creating resource", map[string]interface{}{"name": name})

	sdkEnv, _, diags := data.toSDK(ctx, nil, common.ClickHouseNames{})
	resp.Diagnostics.Append(diags...)
	// User names unknown at plan time skip the ModifyPlan password check.
	resp.Diagnostics.Append(common.ValidateClickHouseUserPasswords(nil, data.ClickHouseClusters)...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiResp, err := r.Client.CreateGCPEnv(ctx, sdkEnv)

	if err != nil {
		clientsupport.AddClientError(&resp.Diagnostics, fmt.Sprintf("Unable to create env %s, got error: %s", name, client.FormatError(err, name)))
		return
	}

	// Reorder node groups, zones, labels and peering connections to respect order in the user's configuration
	apiResp.CreateGCPEnv.Spec.NodeGroups = common.ReorderByKey(data.NodeGroups, apiResp.CreateGCPEnv.Spec.NodeGroups,
		func(m common.NodeGroupsModel) string { return m.NodeType.ValueString() },
		func(s *client.GCPEnvSpecFragment_NodeGroups) string { return s.NodeType },
	)
	resp.Diagnostics.Append(reorderNodeGroupZones(ctx, data.NodeGroups, apiResp.CreateGCPEnv.Spec.NodeGroups)...)
	apiResp.CreateGCPEnv.Spec.Zones, diags = common.ReorderList(ctx, data.Zones, apiResp.CreateGCPEnv.Spec.Zones)
	resp.Diagnostics.Append(diags...)
	apiResp.CreateGCPEnv.Spec.Labels = common.ReorderByKey(data.Labels, apiResp.CreateGCPEnv.Spec.Labels,
		func(m common.KeyValueModel) string { return m.Key.ValueString() },
		func(s *client.GCPEnvSpecFragment_Labels) string { return s.Key },
	)
	apiResp.CreateGCPEnv.Spec.PeeringConnections = common.ReorderByKey(data.PeeringConnections, apiResp.CreateGCPEnv.Spec.PeeringConnections,
		func(m GCPEnvPeeringConnectionModel) string { return m.NetworkName.ValueString() },
		func(s *client.GCPEnvSpecFragment_PeeringConnections) string { return s.NetworkName },
	)
	data.Id = data.Name
	data.Zones, diags = common.ListToModel(apiResp.CreateGCPEnv.Spec.Zones)
	resp.Diagnostics.Append(diags...)
	data.NodeGroups, diags = nodeGroupsToModel(apiResp.CreateGCPEnv.Spec.NodeGroups)
	resp.Diagnostics.Append(diags...)
	data.SpecRevision = types.Int64Value(apiResp.CreateGCPEnv.SpecRevision)
	data.ClickHouseClusters, diags = clickHouseClustersToModel(data.ClickHouseClusters, apiResp.CreateGCPEnv.Spec.ClickHouseClusters)
	resp.Diagnostics.Append(diags...)
	data.ClickHouseKeepers = clickHouseKeepersToModel(data.ClickHouseKeepers, apiResp.CreateGCPEnv.Spec.ClickHouseKeepers)

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Trace(ctx, "created resource", map[string]interface{}{"name": name})
	diags = resp.State.Set(ctx, &data)
	resp.Diagnostics.Append(diags...)
}

func (r *GCPEnvResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *GCPEnvResourceModel

	diags := req.State.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	envName := data.Name.ValueString()
	tflog.Trace(ctx, "getting environment", map[string]interface{}{"name": envName})
	apiResp, err := r.Client.GetGCPEnv(ctx, envName)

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

	if apiResp.GCPEnv == nil {
		tflog.Trace(ctx, "removing resource from state", map[string]interface{}{"name": envName})
		resp.State.RemoveResource(ctx)
		return
	}

	// Reorder node groups, zones, labels and peering connections to respect order in the user's configuration
	apiResp.GCPEnv.Spec.NodeGroups = common.ReorderByKey(data.NodeGroups, apiResp.GCPEnv.Spec.NodeGroups,
		func(m common.NodeGroupsModel) string { return m.NodeType.ValueString() },
		func(s *client.GCPEnvSpecFragment_NodeGroups) string { return s.NodeType },
	)
	resp.Diagnostics.Append(reorderNodeGroupZones(ctx, data.NodeGroups, apiResp.GCPEnv.Spec.NodeGroups)...)
	apiResp.GCPEnv.Spec.Zones, diags = common.ReorderList(ctx, data.Zones, apiResp.GCPEnv.Spec.Zones)
	resp.Diagnostics.Append(diags...)
	apiResp.GCPEnv.Spec.Labels = common.ReorderByKey(data.Labels, apiResp.GCPEnv.Spec.Labels,
		func(m common.KeyValueModel) string { return m.Key.ValueString() },
		func(s *client.GCPEnvSpecFragment_Labels) string { return s.Key },
	)
	apiResp.GCPEnv.Spec.PeeringConnections = common.ReorderByKey(data.PeeringConnections, apiResp.GCPEnv.Spec.PeeringConnections,
		func(m GCPEnvPeeringConnectionModel) string { return m.NetworkName.ValueString() },
		func(s *client.GCPEnvSpecFragment_PeeringConnections) string { return s.NetworkName },
	)
	common.ReadClickHouse(ctx, req, resp, envName, data.clickHouse(), func() diag.Diagnostics {
		return data.toModel(*apiResp.GCPEnv)
	})
	if resp.Diagnostics.HasError() {
		return
	}
	data.Id = data.Name

	diags = resp.State.Set(ctx, &data)
	resp.Diagnostics.Append(diags...)
}

func (r *GCPEnvResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *GCPEnvResourceModel

	diags := req.Plan.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state *GCPEnvResourceModel
	diags = req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := data.Name.ValueString()
	tflog.Trace(ctx, "updating resource", map[string]interface{}{"name": name})

	var sdkEnv client.UpdateGCPEnvInput
	var apiResp *client.UpdateGCPEnv
	common.UpdateClickHouse(ctx, req, resp, name, state.clickHouse(), data.clickHouse(), common.ClickHouseUpdateSteps{
		Build: func(unconfirmed common.ClickHouseNames) (bool, diag.Diagnostics) {
			var diags diag.Diagnostics
			_, sdkEnv, diags = data.toSDK(ctx, &state.GCPEnvModel, unconfirmed)
			return sdkEnv.Spec.ClickHouseClustersPatch != nil || sdkEnv.Spec.ClickHouseKeepersPatch != nil, diags
		},
		Send: func() (err error) {
			apiResp, err = r.Client.UpdateGCPEnv(ctx, sdkEnv)
			return err
		},
		Map: func() diag.Diagnostics {
			return data.applyUpdate(ctx, apiResp.UpdateGCPEnv)
		},
		ReadLive: r.readEnvClickHouse,
	})
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Trace(ctx, "updated resource", map[string]interface{}{"name": name})
	diags = resp.State.Set(ctx, &data)
	resp.Diagnostics.Append(diags...)
}

func (model *GCPEnvModel) applyUpdate(ctx context.Context, env client.UpdateGCPEnv_UpdateGCPEnv) diag.Diagnostics {
	// Reorder node groups, zones, labels and peering connections to respect order in the user's configuration
	env.Spec.NodeGroups = common.ReorderByKey(model.NodeGroups, env.Spec.NodeGroups,
		func(m common.NodeGroupsModel) string { return m.NodeType.ValueString() },
		func(s *client.GCPEnvSpecFragment_NodeGroups) string { return s.NodeType },
	)
	diags := reorderNodeGroupZones(ctx, model.NodeGroups, env.Spec.NodeGroups)
	var d diag.Diagnostics
	env.Spec.Zones, d = common.ReorderList(ctx, model.Zones, env.Spec.Zones)
	diags.Append(d...)
	env.Spec.Labels = common.ReorderByKey(model.Labels, env.Spec.Labels,
		func(m common.KeyValueModel) string { return m.Key.ValueString() },
		func(s *client.GCPEnvSpecFragment_Labels) string { return s.Key },
	)
	env.Spec.PeeringConnections = common.ReorderByKey(model.PeeringConnections, env.Spec.PeeringConnections,
		func(m GCPEnvPeeringConnectionModel) string { return m.NetworkName.ValueString() },
		func(s *client.GCPEnvSpecFragment_PeeringConnections) string { return s.NetworkName },
	)
	model.Zones, d = common.ListToModel(env.Spec.Zones)
	diags.Append(d...)
	model.NodeGroups, d = nodeGroupsToModel(env.Spec.NodeGroups)
	diags.Append(d...)
	model.SpecRevision = types.Int64Value(env.SpecRevision)
	model.ClickHouseClusters, d = clickHouseClustersToModel(model.ClickHouseClusters, env.Spec.ClickHouseClusters)
	diags.Append(d...)
	model.ClickHouseKeepers = clickHouseKeepersToModel(model.ClickHouseKeepers, env.Spec.ClickHouseKeepers)
	return diags
}

func (r *GCPEnvResource) readEnvClickHouse(ctx context.Context, envName string) (*common.ClickHouseLive, diag.Diagnostics) {
	var diags diag.Diagnostics
	current, err := r.Client.GetGCPEnv(ctx, envName)
	if err != nil {
		clientsupport.AddClientError(&diags, fmt.Sprintf("Unable to read env %s to check the planned ClickHouse changes, got error: %s", envName, client.FormatError(err, envName)))
		return nil, diags
	}
	if current.GCPEnv == nil {
		return nil, diags
	}

	spec := current.GCPEnv.Spec
	return common.NewClickHouseLive(current.GCPEnv.SpecRevision, spec.ClickHouseClusters, spec.ClickHouseKeepers), diags
}

func (r *GCPEnvResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *GCPEnvResourceModel

	diags := req.State.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	envName := data.Name.ValueString()
	envStatus, err := r.Client.GetGCPEnvStatus(ctx, envName)
	if err != nil {
		notFound, _ := client.IsNotFoundError(err)
		if notFound {
			tflog.Trace(ctx, "deleted resource", map[string]interface{}{"name": envName})
		} else {
			clientsupport.AddClientError(&resp.Diagnostics, fmt.Sprintf("Unable to read env status %s, got error: %s", envName, err))
		}
		return
	}

	if envStatus.GCPEnv == nil {
		tflog.Trace(ctx, "deleted resource", map[string]interface{}{"name": envName})
		return
	}

	resp.Diagnostics.Append(common.ValidateForceDestroy(envName, data.ForceDestroy.ValueBool())...)
	if resp.Diagnostics.HasError() {
		return
	}

	if len(envStatus.GCPEnv.Status.Errors) > 0 {
		for _, err := range envStatus.GCPEnv.Status.Errors {
			resp.Diagnostics.Append(common.ValidateDisconnected(
				envName,
				string(err.Code),
				envStatus.GCPEnv.Status.AppliedSpecRevision,
				data.SkipDeprovisionOnDestroy.ValueBool(),
				data.AllowDeleteWhileDisconnected.ValueBool(),
			)...)
			if resp.Diagnostics.HasError() {
				return
			}
		}
	}

	apiResp, err := r.Client.DeleteGCPEnv(ctx, client.DeleteGCPEnvInput{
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

	common.WaitForDeletion(ctx, resp, envName, apiResp.DeleteGCPEnv.PendingMfa,
		func(ctx context.Context, name string) (bool, error) {
			status, err := r.Client.GetGCPEnvStatus(ctx, name)
			if err != nil {
				return false, err
			}
			if status.GCPEnv == nil {
				return false, common.ErrEnvNotFound
			}
			return status.GCPEnv.Status.PendingDelete, nil
		},
		deleteTimeout,
		common.MFATimeout,
	)
}
