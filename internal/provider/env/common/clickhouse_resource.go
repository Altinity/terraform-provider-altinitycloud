package env

import (
	"context"
	"fmt"

	clientsupport "github.com/altinity/terraform-provider-altinitycloud/internal/provider/common"
	"github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Points into a resource model, so the shared Read and Update flows can fill it in place.
type ClickHouseAttributes[C ClickHouseClusterModel, K any] struct {
	AllowDataLoss *types.Bool
	SpecRevision  *types.Int64
	Clusters      *map[string]C
	Keepers       *map[string]K
}

// The env-specific SDK calls of an update, which share the variables they set through their closures.
type ClickHouseUpdateSteps struct {
	// Builds the update request and reports whether it patches ClickHouse entries.
	Build    func(unconfirmed ClickHouseNames) (patched bool, diags diag.Diagnostics)
	Send     func() error
	Map      func() diag.Diagnostics
	ReadLive ClickHouseLiveReader
}

type clickHouseClusterFragment[Connectivity ClickHouseConnectivityFragment] interface {
	GetName() string
	GetKeeper() string
	GetConnectivity() Connectivity
}

func NewClickHouseLive[
	Conn ClickHouseConnectivityFragment,
	C clickHouseClusterFragment[Conn],
	K interface{ GetName() string },
](specRevision int64, clusters []C, keepers []K) *ClickHouseLive {
	live := &ClickHouseLive{SpecRevision: specRevision, Clusters: map[string]liveClickHouseCluster{}}
	for _, c := range clusters {
		if name := c.GetName(); name != "" {
			live.Clusters[name] = liveClickHouseCluster{keeper: c.GetKeeper(), connectivity: c.GetConnectivity()}
		}
	}
	for _, k := range keepers {
		if name := k.GetName(); name != "" {
			live.Keepers = append(live.Keepers, name)
		}
	}
	return live
}

// mapEnv maps the env the API returned onto the model, keeping only the entries the model already holds.
func ReadClickHouse[C ClickHouseClusterModel, K any](ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse, envName string, model ClickHouseAttributes[C, K], mapEnv func() diag.Diagnostics) {
	// A state written before the attribute existed holds null, which the default would plan as a change.
	if model.AllowDataLoss.IsNull() {
		*model.AllowDataLoss = types.BoolValue(false)
	}

	imported, diags := GetClickHouseImport(ctx, req.Private)
	resp.Diagnostics.Append(diags...)
	*model.Clusters = SeedClickHouseImport(*model.Clusters, imported.Clusters)
	*model.Keepers = SeedClickHouseImport(*model.Keepers, imported.Keepers)

	resp.Diagnostics.Append(mapEnv()...)
	resp.Diagnostics.Append(ValidateClickHouseImport(envName, imported, SortedKeys(*model.Clusters), SortedKeys(*model.Keepers))...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !imported.IsEmpty() {
		resp.Diagnostics.Append(ClearClickHouseImport(ctx, resp.Private)...)
	}
	resp.Diagnostics.Append(ClearClickHouseUnconfirmed(ctx, resp.Private)...)
}

func UpdateClickHouse[C ClickHouseClusterModel, K any](ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse, envName string, prior, planned ClickHouseAttributes[C, K], steps ClickHouseUpdateSteps) {
	unconfirmed, diags := GetClickHouseUnconfirmed(ctx, req.Private)
	resp.Diagnostics.Append(diags...)
	patched, diags := steps.Build(unconfirmed)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(ValidateClickHouseUpdate(ctx, envName, *planned.AllowDataLoss, *prior.SpecRevision, patched,
		*prior.Clusters, *planned.Clusters, *prior.Keepers, *planned.Keepers, steps.ReadLive)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := steps.Send(); err != nil {
		clientsupport.AddClientError(&resp.Diagnostics, fmt.Sprintf("Unable to update env %s, got error: %s", envName, client.FormatError(err, envName)))
		// A refused request created nothing, and recording it could claim a same-named console entry made before the refresh.
		if client.MayHaveApplied(err) {
			added, diags := RecordAddedClickHouseEntries(ctx, &resp.State, *prior.Clusters, *planned.Clusters, *prior.Keepers, *planned.Keepers)
			resp.Diagnostics.Append(diags...)
			resp.Diagnostics.Append(SetClickHouseUnconfirmed(ctx, resp.Private, unconfirmed.Union(added))...)
		}
		return
	}
	// The API answered, so everything the request sent now exists.
	resp.Diagnostics.Append(ClearClickHouseUnconfirmed(ctx, resp.Private)...)

	// Mapping overwrites these, and a failed mapping can leave values it could not represent.
	plannedClusters, plannedKeepers := *planned.Clusters, *planned.Keepers

	resp.Diagnostics.Append(steps.Map()...)
	if resp.Diagnostics.HasError() {
		_, diags := RecordAddedClickHouseEntries(ctx, &resp.State, *prior.Clusters, plannedClusters, *prior.Keepers, plannedKeepers)
		resp.Diagnostics.Append(diags...)
	}
}
