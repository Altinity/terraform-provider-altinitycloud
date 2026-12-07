package env

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/types"

	clientsupport "github.com/altinity/terraform-provider-altinitycloud/internal/provider/common"
	common "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/common"
	"github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var _ resource.Resource = &AWSEnvResource{}
var _ resource.ResourceWithConfigure = &AWSEnvResource{}
var _ resource.ResourceWithImportState = &AWSEnvResource{}
var _ resource.ResourceWithModifyPlan = &AWSEnvResource{}
var _ resource.ResourceWithValidateConfig = &AWSEnvResource{}

func NewAWSEnvResource() resource.Resource {
	return &AWSEnvResource{}
}

type AWSEnvResource struct {
	common.EnvResourceBase
}

func (r *AWSEnvResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_env_aws"
}

func (r *AWSEnvResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	envName, imported, err := common.ParseClickHouseImportID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Import ID",
			fmt.Sprintf("Expected \"<env>\" or \"<env>:clusters=<name>,...;keepers=<name>,...\", got %q: %s.", req.ID, err))
		return
	}

	req.ID = envName
	r.EnvResourceBase.ImportState(ctx, req, resp)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(common.SetClickHouseImport(ctx, resp.Private, imported)...)
}

func (r *AWSEnvResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	r.EnvResourceBase.ModifyPlan(ctx, req, resp)
	if req.Plan.Raw.IsNull() || resp.Diagnostics.HasError() {
		return
	}

	plannedClusters, priorClusters, removedClusters, diags := readClickHouse[AWSEnvClickHouseClusterModel](ctx, req, "clickhouse_clusters")
	resp.Diagnostics.Append(diags...)
	plannedKeepers, priorKeepers, removedKeepers, diags := readClickHouse[AWSEnvClickHouseKeeperModel](ctx, req, "clickhouse_keepers")
	resp.Diagnostics.Append(diags...)
	var forceDestroyClusters types.Bool
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("force_destroy_clusters"), &forceDestroyClusters)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(common.ValidateClickHouseRemovals(forceDestroyClusters, removedClusters, removedKeepers)...)

	resp.Diagnostics.Append(validateClickHouseUserPasswords(priorClusters, plannedClusters)...)
	if req.State.Raw.IsNull() {
		return
	}

	var envName, priorEnvName types.String
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("name"), &envName)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("name"), &priorEnvName)...)
	// A new name replaces the env, and the new one does not exist yet to collide with.
	if !envName.Equal(priorEnvName) {
		return
	}
	resp.Diagnostics.Append(r.rejectClickHouseCollisions(ctx, envName.ValueString(), priorClusters, plannedClusters, priorKeepers, plannedKeepers)...)
}

func readClickHouse[M any](ctx context.Context, req resource.ModifyPlanRequest, attribute string) (planned, prior map[string]M, removed []string, diags diag.Diagnostics) {
	p := path.Root(attribute)

	var plan, state types.Map
	diags.Append(req.Plan.GetAttribute(ctx, p, &plan)...)
	if !req.State.Raw.IsNull() {
		diags.Append(req.State.GetAttribute(ctx, p, &state)...)
	}
	if diags.HasError() {
		return nil, nil, nil, diags
	}

	var d diag.Diagnostics
	planned, d = common.ObjectsFromMap[M](ctx, plan)
	diags.Append(d...)
	prior, d = common.ObjectsFromMap[M](ctx, state)
	diags.Append(d...)
	return planned, prior, common.ClickHouseNamesRemoved(prior, plan), diags
}

func (r *AWSEnvResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	resp.Diagnostics.Append(common.ValidateDatadogConfig(ctx, req.Config)...)
}

func (r *AWSEnvResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *AWSEnvResourceModel

	diags := req.Plan.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	envName := data.Name.ValueString()
	tflog.Trace(ctx, "creating resource", map[string]interface{}{"name": envName})

	sdkEnv, _, diags := data.toSDK(ctx, nil)
	resp.Diagnostics.Append(diags...)
	// User names unknown at plan time skip the ModifyPlan password check.
	resp.Diagnostics.Append(validateClickHouseUserPasswords(nil, data.ClickHouseClusters)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(r.rejectExistingEnv(ctx, envName)...)
	if resp.Diagnostics.HasError() {
		return
	}
	spec, specRevision, diags := r.createAWSEnv(ctx, envName, sdkEnv)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Reorder node groups, zones and tags to respect order in the user's configuration
	spec.NodeGroups = common.ReorderByKey(data.NodeGroups, spec.NodeGroups,
		func(m common.NodeGroupsModel) string { return m.NodeType.ValueString() },
		func(s *client.AWSEnvSpecFragment_NodeGroups) string { return s.NodeType },
	)
	resp.Diagnostics.Append(reorderNodeGroupZones(ctx, data.NodeGroups, spec.NodeGroups)...)
	spec.Zones, diags = common.ReorderList(ctx, data.Zones, spec.Zones)
	resp.Diagnostics.Append(diags...)
	spec.Tags = common.ReorderByKey(data.Tags, spec.Tags,
		func(m common.KeyValueModel) string { return m.Key.ValueString() },
		func(s *client.AWSEnvSpecFragment_Tags) string { return s.Key },
	)
	spec.PeeringConnections = common.ReorderByKey(data.PeeringConnections, spec.PeeringConnections,
		func(m AWSEnvPeeringConnectionModel) string { return m.VpcID.ValueString() },
		func(s *client.AWSEnvSpecFragment_PeeringConnections) string { return s.VpcID },
	)
	data.Id = data.Name
	data.Zones, diags = common.ListToModel(spec.Zones)
	resp.Diagnostics.Append(diags...)
	data.NodeGroups, diags = nodeGroupsToModel(spec.NodeGroups)
	resp.Diagnostics.Append(diags...)
	data.SpecRevision = types.Int64Value(specRevision)
	data.ResourcePrefix = types.StringValue(spec.ResourcePrefix)
	data.ClickHouseClusters, diags = clickHouseClustersToModel(data.ClickHouseClusters, spec.ClickHouseClusters)
	resp.Diagnostics.Append(diags...)
	data.ClickHouseKeepers = clickHouseKeepersToModel(data.ClickHouseKeepers, spec.ClickHouseKeepers)

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Trace(ctx, "created resource", map[string]interface{}{"name": envName})
	diags = resp.State.Set(ctx, &data)
	resp.Diagnostics.Append(diags...)
}

// Without this check, an env found after a failed create could be someone else's.
func (r *AWSEnvResource) rejectExistingEnv(ctx context.Context, envName string) diag.Diagnostics {
	var diags diag.Diagnostics
	existing, err := r.Client.GetAWSEnv(ctx, envName)
	if notFound, _ := client.IsNotFoundError(err); err != nil && !notFound {
		clientsupport.AddClientError(&diags, fmt.Sprintf("Unable to check whether env %s exists, got error: %s", envName, client.FormatError(err, envName)))
		return diags
	}
	if existing.GetAWSEnv() != nil {
		diags.AddAttributeError(path.Root("name"), "Environment Already Exists",
			fmt.Sprintf("Env %s already exists. To manage it with Terraform, import it instead of creating it.", envName))
	}
	return diags
}

// A create can go through even when its answer is lost; the env did not exist before, so finding it now means this request made it.
func (r *AWSEnvResource) createAWSEnv(ctx context.Context, envName string, input client.CreateAWSEnvInput) (*client.AWSEnvSpecFragment, int64, diag.Diagnostics) {
	var diags diag.Diagnostics
	apiResp, err := r.Client.CreateAWSEnv(ctx, input)
	if err == nil {
		return apiResp.CreateAWSEnv.Spec, apiResp.CreateAWSEnv.SpecRevision, diags
	}

	createErr := fmt.Sprintf("Unable to create env %s, got error: %s", envName, client.FormatError(err, envName))
	if client.MayHaveApplied(err) {
		if created, getErr := r.Client.GetAWSEnv(ctx, envName); getErr == nil && created.GetAWSEnv() != nil {
			diags.AddWarning("Environment Created Despite Error", createErr+"\n\nThe env exists now, so the request went through and Terraform tracks it.")
			return created.AWSEnv.Spec, created.AWSEnv.SpecRevision, diags
		}
	}
	clientsupport.AddClientError(&diags, createErr)
	return nil, 0, diags
}

func (r *AWSEnvResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *AWSEnvResourceModel
	diags := req.State.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	envName := data.Name.ValueString()
	tflog.Trace(ctx, "getting environment", map[string]interface{}{"name": envName})
	apiResp, err := r.Client.GetAWSEnv(ctx, envName)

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

	if apiResp.AWSEnv == nil {
		tflog.Trace(ctx, "removing resource from state", map[string]interface{}{"name": envName})
		resp.State.RemoveResource(ctx)
		return
	}

	imported, diags := common.GetClickHouseImport(ctx, req.Private)
	resp.Diagnostics.Append(diags...)
	data.ClickHouseClusters = common.SeedClickHouseImport(data.ClickHouseClusters, imported.Clusters)
	data.ClickHouseKeepers = common.SeedClickHouseImport(data.ClickHouseKeepers, imported.Keepers)

	// Reorder node groups, zones and tags to respect order in the user's configuration
	apiResp.AWSEnv.Spec.NodeGroups = common.ReorderByKey(data.NodeGroups, apiResp.AWSEnv.Spec.NodeGroups,
		func(m common.NodeGroupsModel) string { return m.NodeType.ValueString() },
		func(s *client.AWSEnvSpecFragment_NodeGroups) string { return s.NodeType },
	)
	resp.Diagnostics.Append(reorderNodeGroupZones(ctx, data.NodeGroups, apiResp.AWSEnv.Spec.NodeGroups)...)
	apiResp.AWSEnv.Spec.Zones, diags = common.ReorderList(ctx, data.Zones, apiResp.AWSEnv.Spec.Zones)
	resp.Diagnostics.Append(diags...)
	apiResp.AWSEnv.Spec.Tags = common.ReorderByKey(data.Tags, apiResp.AWSEnv.Spec.Tags,
		func(m common.KeyValueModel) string { return m.Key.ValueString() },
		func(s *client.AWSEnvSpecFragment_Tags) string { return s.Key },
	)
	apiResp.AWSEnv.Spec.PeeringConnections = common.ReorderByKey(data.PeeringConnections, apiResp.AWSEnv.Spec.PeeringConnections,
		func(m AWSEnvPeeringConnectionModel) string { return m.VpcID.ValueString() },
		func(s *client.AWSEnvSpecFragment_PeeringConnections) string { return s.VpcID },
	)
	diags = data.toModel(*apiResp.AWSEnv)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(common.ValidateClickHouseImport(envName, imported,
		common.SortedKeys(data.ClickHouseClusters), common.SortedKeys(data.ClickHouseKeepers))...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.Id = data.Name
	if !imported.IsEmpty() {
		resp.Diagnostics.Append(common.ClearClickHouseImport(ctx, resp.Private)...)
	}

	diags = resp.State.Set(ctx, &data)
	resp.Diagnostics.Append(diags...)
}

func (r *AWSEnvResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *AWSEnvResourceModel

	diags := req.Plan.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state *AWSEnvResourceModel
	diags = req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	envName := data.Name.ValueString()
	tflog.Trace(ctx, "updating resource", map[string]interface{}{"name": envName})

	_, sdkEnv, diags := data.toSDK(ctx, &state.AWSEnvModel)
	resp.Diagnostics.Append(diags...)
	// Names unknown at plan time slip past the ModifyPlan checks, and the env can change between plan and apply.
	resp.Diagnostics.Append(validateClickHouseUserPasswords(state.ClickHouseClusters, data.ClickHouseClusters)...)
	resp.Diagnostics.Append(common.ValidateClickHouseRemovals(data.ForceDestroyClusters,
		common.ClickHouseNamesToDelete(state.ClickHouseClusters, data.ClickHouseClusters),
		common.ClickHouseNamesToDelete(state.ClickHouseKeepers, data.ClickHouseKeepers),
	)...)
	resp.Diagnostics.Append(r.rejectClickHouseCollisions(ctx, envName, state.ClickHouseClusters, data.ClickHouseClusters, state.ClickHouseKeepers, data.ClickHouseKeepers)...)
	if resp.Diagnostics.HasError() {
		return
	}
	apiResp, err := r.Client.UpdateAWSEnv(ctx, sdkEnv)

	if err != nil {
		clientsupport.AddClientError(&resp.Diagnostics, fmt.Sprintf("Unable to update env %s, got error: %s", envName, client.FormatError(err, envName)))
		// A refused request created nothing, and recording it could claim a same-named console entry made before the refresh.
		if client.MayHaveApplied(err) {
			resp.Diagnostics.Append(recordAddedClickHouse(ctx, &resp.State, state, data.ClickHouseClusters, data.ClickHouseKeepers)...)
		}
		return
	}

	// Mapping overwrites these, and a failed mapping can leave values it could not represent.
	plannedClusters, plannedKeepers := data.ClickHouseClusters, data.ClickHouseKeepers

	// Reorder node groups, zones and tags to respect order in the user's configuration
	apiResp.UpdateAWSEnv.Spec.NodeGroups = common.ReorderByKey(data.NodeGroups, apiResp.UpdateAWSEnv.Spec.NodeGroups,
		func(m common.NodeGroupsModel) string { return m.NodeType.ValueString() },
		func(s *client.AWSEnvSpecFragment_NodeGroups) string { return s.NodeType },
	)
	resp.Diagnostics.Append(reorderNodeGroupZones(ctx, data.NodeGroups, apiResp.UpdateAWSEnv.Spec.NodeGroups)...)
	apiResp.UpdateAWSEnv.Spec.Zones, diags = common.ReorderList(ctx, data.Zones, apiResp.UpdateAWSEnv.Spec.Zones)
	resp.Diagnostics.Append(diags...)
	apiResp.UpdateAWSEnv.Spec.Tags = common.ReorderByKey(data.Tags, apiResp.UpdateAWSEnv.Spec.Tags,
		func(m common.KeyValueModel) string { return m.Key.ValueString() },
		func(s *client.AWSEnvSpecFragment_Tags) string { return s.Key },
	)
	apiResp.UpdateAWSEnv.Spec.PeeringConnections = common.ReorderByKey(data.PeeringConnections, apiResp.UpdateAWSEnv.Spec.PeeringConnections,
		func(m AWSEnvPeeringConnectionModel) string { return m.VpcID.ValueString() },
		func(s *client.AWSEnvSpecFragment_PeeringConnections) string { return s.VpcID },
	)
	data.Zones, diags = common.ListToModel(apiResp.UpdateAWSEnv.Spec.Zones)
	resp.Diagnostics.Append(diags...)
	data.NodeGroups, diags = nodeGroupsToModel(apiResp.UpdateAWSEnv.Spec.NodeGroups)
	resp.Diagnostics.Append(diags...)
	data.SpecRevision = types.Int64Value(apiResp.UpdateAWSEnv.SpecRevision)
	data.ResourcePrefix = types.StringValue(apiResp.UpdateAWSEnv.Spec.ResourcePrefix)
	data.ClickHouseClusters, diags = clickHouseClustersToModel(data.ClickHouseClusters, apiResp.UpdateAWSEnv.Spec.ClickHouseClusters)
	resp.Diagnostics.Append(diags...)
	data.ClickHouseKeepers = clickHouseKeepersToModel(data.ClickHouseKeepers, apiResp.UpdateAWSEnv.Spec.ClickHouseKeepers)

	if resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(recordAddedClickHouse(ctx, &resp.State, state, plannedClusters, plannedKeepers)...)
		return
	}

	tflog.Trace(ctx, "updated resource", map[string]interface{}{"name": envName})
	diags = resp.State.Set(ctx, &data)
	resp.Diagnostics.Append(diags...)
}

// On a failed update the response state is the prior one, which would lose entries the request did create.
func recordAddedClickHouse(ctx context.Context, s *tfsdk.State, prior *AWSEnvResourceModel, clusters map[string]AWSEnvClickHouseClusterModel, keepers map[string]AWSEnvClickHouseKeeperModel) diag.Diagnostics {
	diags := common.RecordAddedClickHouse(ctx, s, "clickhouse_clusters", prior.ClickHouseClusters, clusters)
	diags.Append(common.RecordAddedClickHouse(ctx, s, "clickhouse_keepers", prior.ClickHouseKeepers, keepers)...)
	return diags
}

// The API refuses a new user without a password, and silently ignores a password type change without one.
func validateClickHouseUserPasswords(prior, planned map[string]AWSEnvClickHouseClusterModel) diag.Diagnostics {
	var diags diag.Diagnostics

	for _, clusterName := range common.SortedKeys(planned) {
		priorUsers := prior[clusterName].Users
		users := planned[clusterName].Users
		for _, userName := range common.SortedKeys(users) {
			u := users[userName]
			if u.Password == nil || !u.Password.EncValue.IsNull() {
				continue
			}
			encValue := path.Root("clickhouse_clusters").AtMapKey(clusterName).AtName("users").AtMapKey(userName).AtName("password").AtName("enc_value")
			priorUser, exists := priorUsers[userName]
			switch {
			case !exists:
				diags.AddAttributeError(encValue, "Missing ClickHouse User Password",
					fmt.Sprintf("User %q in cluster %q does not exist yet, and the API requires a password to create it. Set enc_value; it can be omitted later to keep the current password.", userName, clusterName))
			case priorUser.Password != nil && !priorUser.Password.Type.IsNull() && !u.Password.Type.IsUnknown() && !u.Password.Type.Equal(priorUser.Password.Type):
				diags.AddAttributeError(encValue, "Missing ClickHouse User Password",
					fmt.Sprintf("User %q in cluster %q changes its password type from %s to %s, which needs a new password in that form. Set enc_value.", userName, clusterName, priorUser.Password.Type.ValueString(), u.Password.Type.ValueString()))
			}
		}
	}

	return diags
}

// Patch Replace upserts by name, so a "pure create" plan can overwrite an unmanaged entry.
func (r *AWSEnvResource) rejectClickHouseCollisions(ctx context.Context, envName string, priorClusters, plannedClusters map[string]AWSEnvClickHouseClusterModel, priorKeepers, plannedKeepers map[string]AWSEnvClickHouseKeeperModel) diag.Diagnostics {
	var diags diag.Diagnostics
	addedClusters := common.ClickHouseNamesAdded(priorClusters, plannedClusters)
	addedKeepers := common.ClickHouseNamesAdded(priorKeepers, plannedKeepers)
	if len(addedClusters) == 0 && len(addedKeepers) == 0 {
		return diags
	}

	current, err := r.Client.GetAWSEnv(ctx, envName)
	if err != nil {
		clientsupport.AddClientError(&diags, fmt.Sprintf("Unable to read env %s before adding ClickHouse entries, got error: %s", envName, client.FormatError(err, envName)))
		return diags
	}
	if current.AWSEnv == nil {
		return diags
	}

	var clusterNames, keeperNames []string
	for _, c := range current.AWSEnv.Spec.ClickHouseClusters {
		if c != nil {
			clusterNames = append(clusterNames, c.Name)
		}
	}
	for _, k := range current.AWSEnv.Spec.ClickHouseKeepers {
		if k != nil {
			keeperNames = append(keeperNames, k.Name)
		}
	}

	clusterCollisions := common.ClickHouseCollisions(addedClusters, clusterNames)
	keeperCollisions := common.ClickHouseCollisions(addedKeepers, keeperNames)
	importID := common.ClickHouseImportID(envName,
		append(common.SortedKeys(priorClusters), clusterCollisions...),
		append(common.SortedKeys(priorKeepers), keeperCollisions...))
	adopt := fmt.Sprintf("To have Terraform manage the existing one instead, import the env with the ID %q, running terraform state rm on it first if it is already in the state.", importID)
	for _, name := range clusterCollisions {
		diags.AddAttributeError(path.Root("clickhouse_clusters"), "ClickHouse Cluster Already Exists",
			fmt.Sprintf("Cluster %q already exists in env %s but is not in the Terraform state, so applying would overwrite its configuration. Rename the new cluster. %s", name, envName, adopt))
	}
	for _, name := range keeperCollisions {
		diags.AddAttributeError(path.Root("clickhouse_keepers"), "ClickHouse Keeper Already Exists",
			fmt.Sprintf("Keeper %q already exists in env %s but is not in the Terraform state, so applying would overwrite its configuration. Rename the new Keeper. %s", name, envName, adopt))
	}

	return diags
}

func (r *AWSEnvResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *AWSEnvResourceModel

	diags := req.State.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	envName := data.Name.ValueString()
	envStatus, err := r.Client.GetAWSEnvStatus(ctx, envName)
	if err != nil {
		notFound, _ := client.IsNotFoundError(err)
		if notFound {
			tflog.Trace(ctx, "deleted resource", map[string]interface{}{"name": envName})
		} else {
			clientsupport.AddClientError(&resp.Diagnostics, fmt.Sprintf("Unable to read env status %s, got error: %s", envName, err))
		}
		return
	}

	if envStatus.AWSEnv == nil {
		tflog.Trace(ctx, "deleted resource", map[string]interface{}{"name": envName})
		return
	}

	resp.Diagnostics.Append(common.ValidateForceDestroy(envName, data.ForceDestroy.ValueBool())...)
	if resp.Diagnostics.HasError() {
		return
	}

	if len(envStatus.AWSEnv.Status.Errors) > 0 {
		for _, err := range envStatus.AWSEnv.Status.Errors {
			resp.Diagnostics.Append(common.ValidateDisconnected(
				envName,
				string(err.Code),
				envStatus.AWSEnv.Status.AppliedSpecRevision,
				data.SkipDeprovisionOnDestroy.ValueBool(),
				data.AllowDeleteWhileDisconnected.ValueBool(),
			)...)
			if resp.Diagnostics.HasError() {
				return
			}
		}
	}

	apiResp, err := r.Client.DeleteAWSEnv(ctx, client.DeleteAWSEnvInput{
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

	common.WaitForDeletion(ctx, resp, envName, apiResp.DeleteAWSEnv.PendingMfa,
		func(ctx context.Context, name string) (bool, error) {
			status, err := r.Client.GetAWSEnvStatus(ctx, name)
			if err != nil {
				return false, err
			}
			if status.AWSEnv == nil {
				return false, common.ErrEnvNotFound
			}
			return status.AWSEnv.Status.PendingDelete, nil
		},
		deleteTimeout,
		common.MFATimeout,
	)
}
