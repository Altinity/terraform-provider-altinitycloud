package env

import (
	"context"
	"fmt"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// A plan can still hold unknown nested objects (disk = var.x), which a struct target refuses.
func ObjectsFromMap[M any](ctx context.Context, m types.Map) (map[string]M, diag.Diagnostics) {
	var diags diag.Diagnostics
	if m.IsNull() || m.IsUnknown() {
		return nil, diags
	}

	lenient := basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true}
	models := make(map[string]M, len(m.Elements()))
	for k, e := range m.Elements() {
		var model M
		// An entry whose value is still unknown keeps its name, or the plan checks take it for a removal.
		if obj, ok := e.(types.Object); ok && !obj.IsNull() && !obj.IsUnknown() {
			diags.Append(obj.As(ctx, &model, lenient)...)
		}
		models[k] = model
	}

	return models, diags
}

type ClickHouseDataLoss struct {
	Path   path.Path
	Detail string
}

func ClickHouseRemovalDataLoss(clusters, keepers []string) []ClickHouseDataLoss {
	var losses []ClickHouseDataLoss
	for _, name := range clusters {
		losses = append(losses, ClickHouseDataLoss{path.Root("clickhouse_clusters"), fmt.Sprintf("Removing cluster %q deletes it and its data.", name)})
	}
	for _, name := range keepers {
		losses = append(losses, ClickHouseDataLoss{path.Root("clickhouse_keepers"), fmt.Sprintf("Removing Keeper %q deletes it and its data.", name)})
	}
	return losses
}

// Allowed losses still warn: the flag tends to stay true long after the change it was set for.
func ValidateClickHouseDataLoss(allow types.Bool, losses []ClickHouseDataLoss) diag.Diagnostics {
	var diags diag.Diagnostics
	if allow.IsUnknown() {
		return diags
	}

	for _, l := range losses {
		if allow.ValueBool() {
			diags.AddAttributeWarning(l.Path, "ClickHouse Data Loss", l.Detail)
			continue
		}
		diags.AddAttributeError(l.Path, "ClickHouse Data Loss Not Allowed", l.Detail+" Set allow_clickhouse_data_loss = true to allow it.")
	}

	return diags
}

// What the env holds right now, managed by Terraform or not.
type ClickHouseLive struct {
	SpecRevision int64
	Clusters     map[string]liveClickHouseCluster
	Keepers      []string
}

type liveClickHouseCluster struct {
	keeper       string
	connectivity ClickHouseConnectivityFragment
}

// Returns nil without an error when the env is gone.
type ClickHouseLiveReader func(ctx context.Context, envName string) (*ClickHouseLive, diag.Diagnostics)

func ClickHouseModifyPlan[C ClickHouseClusterModel, K any](ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, read ClickHouseLiveReader) {
	plannedClusters, priorClusters, removedClusters, clustersKnown, diags := readClickHousePlan[C](ctx, req, "clickhouse_clusters")
	resp.Diagnostics.Append(diags...)
	plannedKeepers, priorKeepers, removedKeepers, keepersKnown, diags := readClickHousePlan[K](ctx, req, "clickhouse_keepers")
	resp.Diagnostics.Append(diags...)
	var allowDataLoss types.Bool
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("allow_clickhouse_data_loss"), &allowDataLoss)...)
	var clusters types.Map
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("clickhouse_clusters"), &clusters)...)
	var envName, priorEnvName types.String
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("name"), &envName)...)
	if !req.State.Raw.IsNull() {
		resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("name"), &priorEnvName)...)
	}
	if resp.Diagnostics.HasError() {
		return
	}
	// A new name replaces the env, and the new one starts with only what the config declares.
	envExists := !req.State.Raw.IsNull() && envName.Equal(priorEnvName)

	// Destroying the old env on a rename is force_destroy_clusters' call, not a loss to report here.
	if envExists {
		losses := append(ClickHouseRemovalDataLoss(removedClusters, removedKeepers),
			clickHouseClusterDataLoss(priorClusters, plannedClusters, unknownExtraDisks(clusters))...)
		resp.Diagnostics.Append(ValidateClickHouseDataLoss(allowDataLoss, losses)...)
	}

	resp.Diagnostics.Append(ValidateClickHouseUserPasswords(priorClusters, plannedClusters)...)

	// An unknown map would read as every entry removed; Update repeats these checks once it is known.
	if !clustersKnown || !keepersKnown {
		return
	}

	if !envExists {
		priorClusters, priorKeepers = nil, nil
	}
	resp.Diagnostics.Append(ValidateClickHouseAgainstEnv(ctx, envName.ValueString(), envExists, priorClusters, plannedClusters, priorKeepers, plannedKeepers, read)...)
}

// Names unknown at plan time slip past the ModifyPlan checks, and the env can change between plan and apply.
func ValidateClickHouseUpdate[C ClickHouseClusterModel, K any](ctx context.Context, envName string, allowDataLoss types.Bool, priorRevision types.Int64, patched bool, priorClusters, plannedClusters map[string]C, priorKeepers, plannedKeepers map[string]K, read ClickHouseLiveReader) diag.Diagnostics {
	var diags diag.Diagnostics
	// A saved plan is applied without a refresh, and the API takes no expected revision to refuse a stale patch itself.
	if patched {
		live, d := read(ctx, envName)
		diags.Append(d...)
		diags.Append(rejectStaleClickHouseUpdate(envName, priorRevision, priorClusters, live)...)
		if diags.HasError() {
			return diags
		}
		read = func(context.Context, string) (*ClickHouseLive, diag.Diagnostics) { return live, nil }
	}

	diags.Append(ValidateClickHouseUserPasswords(priorClusters, plannedClusters)...)
	losses := append(ClickHouseRemovalDataLoss(
		ClickHouseNamesToDelete(priorClusters, plannedClusters),
		ClickHouseNamesToDelete(priorKeepers, plannedKeepers),
	), clickHouseClusterDataLoss(priorClusters, plannedClusters, nil)...)
	// The plan already warned about the allowed ones.
	diags.Append(ValidateClickHouseDataLoss(allowDataLoss, losses).Errors()...)
	diags.Append(ValidateClickHouseAgainstEnv(ctx, envName, true, priorClusters, plannedClusters, priorKeepers, plannedKeepers, read)...)
	return diags
}

func rejectStaleClickHouseUpdate[C ClickHouseClusterModel](envName string, priorRevision types.Int64, prior map[string]C, live *ClickHouseLive) diag.Diagnostics {
	var diags diag.Diagnostics
	if live == nil {
		return diags
	}
	if !priorRevision.IsNull() && !priorRevision.IsUnknown() && live.SpecRevision != priorRevision.ValueInt64() {
		diags.AddAttributeError(path.Root("spec_revision"), "Environment Changed Since Plan",
			fmt.Sprintf("Env %s changed after Terraform last read it (spec revision %d, now %d). The ClickHouse changes were planned against the old configuration and could undo or delete what changed. Plan again to check them against the current env.",
				envName, priorRevision.ValueInt64(), live.SpecRevision))
		return diags
	}

	// Two writes in the same second can have the same spec revision.
	for _, name := range SortedKeys(prior) {
		before := prior[name].ClickHouseConnectivity()
		current, ok := live.Clusters[name]
		if !ok || before == nil || before.ChangesFrom(ClickHouseConnectivityToModel(current.connectivity)) == nil {
			continue
		}
		diags.AddAttributeError(path.Root("clickhouse_clusters").AtMapKey(name).AtName("connectivity"), "ClickHouse Connectivity Changed Since Plan",
			fmt.Sprintf("Connectivity settings for cluster %q in env %s changed after Terraform last read them. Plan again to review the current settings.", name, envName))
	}
	return diags
}

func readClickHousePlan[M any](ctx context.Context, req resource.ModifyPlanRequest, attribute string) (planned, prior map[string]M, removed []string, known bool, diags diag.Diagnostics) {
	p := path.Root(attribute)

	var plan, state types.Map
	diags.Append(req.Plan.GetAttribute(ctx, p, &plan)...)
	if !req.State.Raw.IsNull() {
		diags.Append(req.State.GetAttribute(ctx, p, &state)...)
	}
	if diags.HasError() {
		return nil, nil, nil, false, diags
	}

	var d diag.Diagnostics
	planned, d = ObjectsFromMap[M](ctx, plan)
	diags.Append(d...)
	prior, d = ObjectsFromMap[M](ctx, state)
	diags.Append(d...)
	if plan.IsUnknown() {
		return planned, prior, nil, false, diags
	}
	return planned, prior, ClickHouseNamesToDelete(prior, planned), true, diags
}

// On a failed update the response state is the prior one, which would lose entries the request did create.
func RecordAddedClickHouseEntries[C, K any](ctx context.Context, s *tfsdk.State, priorClusters, clusters map[string]C, priorKeepers, keepers map[string]K) (ClickHouseNames, diag.Diagnostics) {
	var added ClickHouseNames
	var diags, d diag.Diagnostics
	added.Clusters, diags = RecordAddedClickHouse(ctx, s, "clickhouse_clusters", priorClusters, clusters)
	added.Keepers, d = RecordAddedClickHouse(ctx, s, "clickhouse_keepers", priorKeepers, keepers)
	diags.Append(d...)
	return added, diags
}

// The API refuses a new user without a password, and silently ignores a password type change without one.
func ValidateClickHouseUserPasswords[C ClickHouseClusterModel](prior, planned map[string]C) diag.Diagnostics {
	var diags diag.Diagnostics

	for _, clusterName := range SortedKeys(planned) {
		var priorUsers map[string]ClickHouseUserModel
		if p, ok := prior[clusterName]; ok {
			priorUsers = p.ClickHouseUsers()
		}
		users := planned[clusterName].ClickHouseUsers()
		for _, userName := range SortedKeys(users) {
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

func clickHouseClusterDataLoss[C ClickHouseClusterModel](prior, planned map[string]C, unknownDisks map[string]bool) []ClickHouseDataLoss {
	var losses []ClickHouseDataLoss
	for _, name := range SortedKeys(planned) {
		before, ok := prior[name]
		if !ok {
			continue
		}
		after := planned[name]
		cluster := path.Root("clickhouse_clusters").AtMapKey(name)

		shards, priorShards := after.ClickHouseShards(), before.ClickHouseShards()
		if !shards.IsNull() && !shards.IsUnknown() && shards.ValueInt64() < priorShards.ValueInt64() {
			losses = append(losses, ClickHouseDataLoss{Path: cluster.AtName("shards"),
				Detail: fmt.Sprintf("Lowering shards of cluster %q from %d to %d deletes the data on the removed shards.", name, priorShards.ValueInt64(), shards.ValueInt64())})
		}
		if unknownDisks[name] {
			continue
		}
		kept := after.ClickHouseExtraDiskNames()
		for _, disk := range before.ClickHouseExtraDiskNames() {
			if !slices.Contains(kept, disk) {
				losses = append(losses, ClickHouseDataLoss{Path: cluster.AtName("extra_disks"),
					Detail: fmt.Sprintf("Removing extra disk %q from cluster %q deletes the data on it.", disk, name)})
			}
		}
	}
	return losses
}

// The lenient plan conversion reads an unknown extra_disks as no disks, which would look like removing all of them.
func unknownExtraDisks(clusters types.Map) map[string]bool {
	unknown := map[string]bool{}
	for name, e := range clusters.Elements() {
		obj, ok := e.(types.Object)
		if !ok || obj.IsNull() || obj.IsUnknown() {
			unknown[name] = true
			continue
		}
		disks, ok := obj.Attributes()["extra_disks"]
		unknown[name] = !ok || disks.IsUnknown()
	}
	return unknown
}

// The env is read only when the plan adds names, deletes Keepers or points a cluster at a Keeper outside the config.
func ValidateClickHouseAgainstEnv[C ClickHouseClusterModel, K any](ctx context.Context, envName string, envExists bool, priorClusters, plannedClusters map[string]C, priorKeepers, plannedKeepers map[string]K, read ClickHouseLiveReader) diag.Diagnostics {
	removedKeepers := ClickHouseNamesToDelete(priorKeepers, plannedKeepers)
	diags := rejectDeletedKeeperReferences(plannedClusters, removedKeepers)

	addedClusters := ClickHouseNamesAdded(priorClusters, plannedClusters)
	addedKeepers := ClickHouseNamesAdded(priorKeepers, plannedKeepers)
	outside := keeperReferencesOutsideConfig(priorClusters, plannedClusters, priorKeepers, plannedKeepers)

	live := &ClickHouseLive{}
	if envExists {
		if len(addedClusters) == 0 && len(addedKeepers) == 0 && len(removedKeepers) == 0 && len(outside) == 0 {
			return diags
		}
		var d diag.Diagnostics
		live, d = read(ctx, envName)
		diags.Append(d...)
		if live == nil {
			return diags
		}
	}

	diags.Append(rejectClickHouseCollisions(envName, live, addedClusters, addedKeepers, SortedKeys(priorClusters), SortedKeys(priorKeepers))...)
	diags.Append(rejectMissingKeepers(envName, live, plannedClusters, outside)...)
	diags.Append(rejectKeepersInUse(live, priorClusters, plannedClusters, removedKeepers)...)
	return diags
}

func plannedKeeper[C ClickHouseClusterModel](c C) (string, bool) {
	keeper := c.ClickHouseKeeper()
	if keeper.IsNull() || keeper.IsUnknown() {
		return "", false
	}
	return keeper.ValueString(), true
}

func rejectDeletedKeeperReferences[C ClickHouseClusterModel](plannedClusters map[string]C, removedKeepers []string) diag.Diagnostics {
	var diags diag.Diagnostics
	for _, name := range SortedKeys(plannedClusters) {
		keeper, ok := plannedKeeper(plannedClusters[name])
		if ok && slices.Contains(removedKeepers, keeper) {
			diags.AddAttributeError(path.Root("clickhouse_clusters").AtMapKey(name).AtName("keeper"), "ClickHouse Keeper Still In Use",
				fmt.Sprintf("Cluster %q uses Keeper %q, which this plan deletes. Point the cluster at another Keeper in the same change, or keep the Keeper.", name, keeper))
		}
	}
	return diags
}

// Unchanged references were checked when they were set, so only new ones cost a read of the env.
func keeperReferencesOutsideConfig[C ClickHouseClusterModel, K any](priorClusters, plannedClusters map[string]C, priorKeepers, plannedKeepers map[string]K) []string {
	var clusters []string
	for _, name := range SortedKeys(plannedClusters) {
		c := plannedClusters[name]
		keeper, ok := plannedKeeper(c)
		if !ok {
			continue
		}
		_, planned := plannedKeepers[keeper]
		_, prior := priorKeepers[keeper]
		if planned || prior {
			continue
		}
		if p, exists := priorClusters[name]; exists && p.ClickHouseKeeper().Equal(c.ClickHouseKeeper()) {
			continue
		}
		clusters = append(clusters, name)
	}
	return clusters
}

func rejectMissingKeepers[C ClickHouseClusterModel](envName string, live *ClickHouseLive, plannedClusters map[string]C, clusters []string) diag.Diagnostics {
	var diags diag.Diagnostics
	for _, name := range clusters {
		keeper := plannedClusters[name].ClickHouseKeeper().ValueString()
		if !slices.Contains(live.Keepers, keeper) {
			diags.AddAttributeError(path.Root("clickhouse_clusters").AtMapKey(name).AtName("keeper"), "ClickHouse Keeper Not Found",
				fmt.Sprintf("Cluster %q uses Keeper %q, but env %s has no Keeper with that name. Add it to clickhouse_keepers, or point the cluster at a Keeper the env has.", name, keeper, envName))
		}
	}
	return diags
}

// Clusters Terraform manages are checked against the plan, so only the env's other clusters are looked at here.
func rejectKeepersInUse[C ClickHouseClusterModel](live *ClickHouseLive, priorClusters, plannedClusters map[string]C, removedKeepers []string) diag.Diagnostics {
	var diags diag.Diagnostics
	for _, name := range SortedKeys(live.Clusters) {
		_, prior := priorClusters[name]
		_, planned := plannedClusters[name]
		keeper := live.Clusters[name].keeper
		if prior || planned || !slices.Contains(removedKeepers, keeper) {
			continue
		}
		diags.AddAttributeError(path.Root("clickhouse_keepers"), "ClickHouse Keeper Still In Use",
			fmt.Sprintf("Keeper %q is used by cluster %q, which Terraform does not manage, so it cannot be deleted. Point that cluster at another Keeper first, or keep the Keeper.", keeper, name))
	}
	return diags
}

// Patch Replace upserts by name, so a "pure create" plan can overwrite an unmanaged entry.
func rejectClickHouseCollisions(envName string, live *ClickHouseLive, addedClusters, addedKeepers, priorClusters, priorKeepers []string) diag.Diagnostics {
	var diags diag.Diagnostics
	clusterCollisions := ClickHouseCollisions(addedClusters, SortedKeys(live.Clusters))
	keeperCollisions := ClickHouseCollisions(addedKeepers, live.Keepers)
	if len(clusterCollisions) == 0 && len(keeperCollisions) == 0 {
		return diags
	}
	importID := ClickHouseImportID(envName,
		append(priorClusters, clusterCollisions...),
		append(priorKeepers, keeperCollisions...))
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
