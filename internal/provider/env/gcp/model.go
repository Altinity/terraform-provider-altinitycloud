package env

import (
	"context"

	common "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/common"

	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type GCPEnvModel struct {
	Id            types.String             `tfsdk:"id"`
	Name          types.String             `tfsdk:"name"`
	CustomDomain  types.String             `tfsdk:"custom_domain"`
	CustomDomains types.List               `tfsdk:"custom_domains"`
	NodeGroups    []common.NodeGroupsModel `tfsdk:"node_groups"`

	Region                    types.String                            `tfsdk:"region"`
	CIDR                      types.String                            `tfsdk:"cidr"`
	GCPProjectID              types.String                            `tfsdk:"gcp_project_id"`
	Zones                     types.List                              `tfsdk:"zones"`
	LoadBalancers             *LoadBalancersModel                     `tfsdk:"load_balancers"`
	LoadBalancingStrategy     types.String                            `tfsdk:"load_balancing_strategy"`
	MaintenanceWindows        []common.MaintenanceWindowModel         `tfsdk:"maintenance_windows"`
	PeeringConnections        []GCPEnvPeeringConnectionModel          `tfsdk:"peering_connections"`
	PrivateServiceConsumers   types.List                              `tfsdk:"private_service_consumers"`
	PrivateServiceConnections []GCPEnvPrivateServiceConnectionModel   `tfsdk:"private_service_connections"`
	Labels                    []common.KeyValueModel                  `tfsdk:"labels"`
	MetricsEndpoint           *common.MetricsEndpointModel            `tfsdk:"metrics_endpoint"`
	Datadog                   *common.DatadogModel                    `tfsdk:"datadog"`
	MFA                       types.Bool                              `tfsdk:"mfa"`
	ClickHouseClusters        map[string]GCPEnvClickHouseClusterModel `tfsdk:"clickhouse_clusters"`
	ClickHouseKeepers         map[string]GCPEnvClickHouseKeeperModel  `tfsdk:"clickhouse_keepers"`

	SpecRevision types.Int64 `tfsdk:"spec_revision"`
}

// Split models: `timeouts`, the delete flags and `allow_clickhouse_data_loss` only exist on the resource schema and the framework requires an exact struct/schema match.
type GCPEnvResourceModel struct {
	GCPEnvModel
	ForceDestroy                 types.Bool     `tfsdk:"force_destroy"`
	ForceDestroyClusters         types.Bool     `tfsdk:"force_destroy_clusters"`
	SkipDeprovisionOnDestroy     types.Bool     `tfsdk:"skip_deprovision_on_destroy"`
	AllowDeleteWhileDisconnected types.Bool     `tfsdk:"allow_delete_while_disconnected"`
	AllowClickHouseDataLoss      types.Bool     `tfsdk:"allow_clickhouse_data_loss"`
	Timeouts                     timeouts.Value `tfsdk:"timeouts"`
}

func (m *GCPEnvResourceModel) clickHouse() common.ClickHouseAttributes[GCPEnvClickHouseClusterModel, GCPEnvClickHouseKeeperModel] {
	return common.ClickHouseAttributes[GCPEnvClickHouseClusterModel, GCPEnvClickHouseKeeperModel]{
		AllowDataLoss: &m.AllowClickHouseDataLoss,
		SpecRevision:  &m.SpecRevision,
		Clusters:      &m.ClickHouseClusters,
		Keepers:       &m.ClickHouseKeepers,
	}
}

type GCPEnvDataSourceModel struct {
	GCPEnvModel
}

type LoadBalancersModel struct {
	Public   *PublicLoadBalancerModel   `tfsdk:"public"`
	Internal *InternalLoadBalancerModel `tfsdk:"internal"`
}

type PublicLoadBalancerModel struct {
	Enabled        types.Bool     `tfsdk:"enabled"`
	SourceIPRanges []types.String `tfsdk:"source_ip_ranges"`
}

type InternalLoadBalancerModel struct {
	Enabled        types.Bool     `tfsdk:"enabled"`
	SourceIPRanges []types.String `tfsdk:"source_ip_ranges"`
}

type GCPEnvPeeringConnectionModel struct {
	ProjectID   types.String `tfsdk:"project_id"`
	NetworkName types.String `tfsdk:"network_name"`
}

type GCPEnvPrivateServiceConnectionModel struct {
	Name   types.String `tfsdk:"name"`
	Target types.String `tfsdk:"target"`
	Alias  types.String `tfsdk:"alias"`
}

// prior is the update's starting state; it decides which ClickHouse entries are deleted and which are not resent.
// Unconfirmed entries may not exist despite being in prior, so they are resent whole.
func (e GCPEnvModel) toSDK(ctx context.Context, prior *GCPEnvModel, unconfirmed common.ClickHouseNames) (sdk.CreateGCPEnvInput, sdk.UpdateGCPEnvInput, diag.Diagnostics) {
	var allDiags diag.Diagnostics

	clickHouseClusters, diags := clickHouseClustersToSDK(ctx, e.ClickHouseClusters)
	allDiags.Append(diags...)
	clickHouseKeepers, diags := clickHouseKeepersToSDK(ctx, e.ClickHouseKeepers)
	allDiags.Append(diags...)
	var priorClusters map[string]GCPEnvClickHouseClusterModel
	var priorKeepers map[string]GCPEnvClickHouseKeeperModel
	if prior != nil {
		priorClusters, priorKeepers = prior.ClickHouseClusters, prior.ClickHouseKeepers
	}
	confirmedClusters := common.WithoutNames(priorClusters, unconfirmed.Clusters)
	updateClusters, diags := clickHouseClustersToSDK(ctx, common.ClickHouseClustersForUpdate(e.ClickHouseClusters, confirmedClusters))
	allDiags.Append(diags...)
	priorClusterInputs, diags := clickHouseClustersToSDK(ctx, common.ClickHouseClustersForUpdate(confirmedClusters, confirmedClusters))
	allDiags.Append(diags...)
	priorKeeperInputs, diags := clickHouseKeepersToSDK(ctx, common.WithoutNames(priorKeepers, unconfirmed.Keepers))
	allDiags.Append(diags...)

	var zones []string
	if !e.Zones.IsUnknown() && !e.Zones.IsNull() {
		diags := e.Zones.ElementsAs(ctx, &zones, false)
		allDiags.Append(diags...)
	}

	maintenanceWindows := common.MaintenanceWindowsToSDK(e.MaintenanceWindows)
	LoadBalancers := loadBalancersToSDK(e.LoadBalancers)
	nodeGroups, diags := nodeGroupsToSDK(ctx, e.NodeGroups)
	allDiags.Append(diags...)
	loadBalancingStrategy := (*sdk.LoadBalancingStrategy)(e.LoadBalancingStrategy.ValueStringPointer())
	metricsEndpoint := common.MetricsEndpointToSDK(e.MetricsEndpoint)
	datadog := common.DatadogToSDK(e.Datadog)
	cloudConnect := false
	customDomain, customDomains, diags := common.CustomDomainsToSDK(ctx, e.CustomDomain, e.CustomDomains)
	allDiags.Append(diags...)

	var labels []*sdk.KeyValueInput
	for _, t := range e.Labels {
		labels = append(labels, &sdk.KeyValueInput{
			Key:   t.Key.ValueString(),
			Value: t.Value.ValueString(),
		})
	}

	peeringConnections := make([]*sdk.GCPEnvPeeringConnectionSpecInput, 0, len(e.PeeringConnections))
	for _, p := range e.PeeringConnections {
		peeringConnections = append(peeringConnections, &sdk.GCPEnvPeeringConnectionSpecInput{
			ProjectID:   p.ProjectID.ValueStringPointer(),
			NetworkName: p.NetworkName.ValueString(),
		})
	}

	var privateServiceConnections []*sdk.GCPEnvPrivateServiceConnectionSpecInput
	for _, c := range e.PrivateServiceConnections {
		privateServiceConnections = append(privateServiceConnections, &sdk.GCPEnvPrivateServiceConnectionSpecInput{
			Name:   c.Name.ValueString(),
			Target: c.Target.ValueString(),
			Alias:  c.Alias.ValueStringPointer(),
		})
	}

	var privateServiceConsumers []string
	if !e.PrivateServiceConsumers.IsUnknown() && !e.PrivateServiceConsumers.IsNull() {
		diags := e.PrivateServiceConsumers.ElementsAs(ctx, &privateServiceConsumers, false)
		allDiags.Append(diags...)
	}

	create := sdk.CreateGCPEnvInput{
		Name: e.Name.ValueString(),
		Spec: &sdk.CreateGCPEnvSpecInput{
			CustomDomain:              customDomain,
			CustomDomains:             customDomains,
			NodeGroups:                nodeGroups,
			GCPProjectID:              e.GCPProjectID.ValueString(),
			Region:                    e.Region.ValueString(),
			Cidr:                      e.CIDR.ValueString(),
			Zones:                     zones,
			LoadBalancingStrategy:     loadBalancingStrategy,
			LoadBalancers:             LoadBalancers,
			MaintenanceWindows:        maintenanceWindows,
			CloudConnect:              &cloudConnect,
			PeeringConnections:        peeringConnections,
			PrivateServiceConsumers:   privateServiceConsumers,
			PrivateServiceConnections: privateServiceConnections,
			Labels:                    labels,
			MetricsEndpoint:           metricsEndpoint,
			Datadog:                   datadog,
			Mfa:                       e.MFA.ValueBoolPointer(),
			ClickHouseClusters:        clickHouseClusters,
			ClickHouseKeepers:         clickHouseKeepers,
		},
	}

	strategy := sdk.UpdateStrategyReplace
	update := sdk.UpdateGCPEnvInput{
		Name:           e.Name.ValueString(),
		UpdateStrategy: &strategy,
		Spec: &sdk.UpdateGCPEnvSpecInput{
			CustomDomain:              customDomain,
			CustomDomains:             customDomains,
			NodeGroups:                nodeGroups,
			Zones:                     zones,
			LoadBalancingStrategy:     loadBalancingStrategy,
			LoadBalancers:             LoadBalancers,
			MaintenanceWindows:        maintenanceWindows,
			PeeringConnections:        peeringConnections,
			PrivateServiceConsumers:   privateServiceConsumers,
			PrivateServiceConnections: privateServiceConnections,
			Labels:                    labels,
			MetricsEndpoint:           metricsEndpoint,
			Datadog:                   datadog,
			Mfa:                       e.MFA.ValueBoolPointer(),
			ClickHouseClustersPatch:   clickHouseClustersPatch(updateClusters, priorClusterInputs, common.ClickHouseNamesToDelete(priorClusters, e.ClickHouseClusters)),
			ClickHouseKeepersPatch:    clickHouseKeepersPatch(clickHouseKeepers, priorKeeperInputs, common.ClickHouseNamesToDelete(priorKeepers, e.ClickHouseKeepers)),
		},
	}

	return create, update, allDiags
}

func (model *GCPEnvModel) toModel(env sdk.GetGCPEnv_GCPEnv) diag.Diagnostics {
	var allDiags diag.Diagnostics
	model.Name = types.StringValue(env.Name)
	model.Region = types.StringValue(env.Spec.Region)
	customDomain, customDomains, diags := common.CustomDomainsToModel(model.CustomDomains, env.Spec.CustomDomain, env.Spec.CustomDomains)
	allDiags.Append(diags...)
	model.CustomDomain = customDomain
	model.CustomDomains = customDomains
	model.CIDR = types.StringValue(env.Spec.Cidr)
	model.GCPProjectID = types.StringValue(env.Spec.GCPProjectID)
	model.LoadBalancingStrategy = types.StringValue(string(env.Spec.LoadBalancingStrategy))
	model.LoadBalancers = loadBalancersToModel(env.Spec.LoadBalancers)

	nodeGroups, diags := nodeGroupsToModel(env.Spec.NodeGroups)
	allDiags.Append(diags...)
	model.NodeGroups = nodeGroups

	// Reorder list fields the API may return out of config order, to avoid drift.
	env.Spec.MaintenanceWindows = common.ReorderByKey(model.MaintenanceWindows, env.Spec.MaintenanceWindows,
		func(m common.MaintenanceWindowModel) string { return m.Name.ValueString() },
		func(s *sdk.GCPEnvSpecFragment_MaintenanceWindows) string { return s.Name },
	)
	env.Spec.PeeringConnections = common.ReorderByKey(model.PeeringConnections, env.Spec.PeeringConnections,
		func(m GCPEnvPeeringConnectionModel) string { return m.NetworkName.ValueString() },
		func(s *sdk.GCPEnvSpecFragment_PeeringConnections) string { return s.NetworkName },
	)
	env.Spec.PrivateServiceConnections = common.ReorderByKey(model.PrivateServiceConnections, env.Spec.PrivateServiceConnections,
		func(m GCPEnvPrivateServiceConnectionModel) string { return m.Name.ValueString() },
		func(s *sdk.GCPEnvSpecFragment_PrivateServiceConnections) string { return s.Name },
	)
	env.Spec.Labels = common.ReorderByKey(model.Labels, env.Spec.Labels,
		func(m common.KeyValueModel) string { return m.Key.ValueString() },
		func(s *sdk.GCPEnvSpecFragment_Labels) string { return s.Key },
	)
	model.MaintenanceWindows = common.MaintenanceWindowsToModel(env.Spec.MaintenanceWindows)

	zones, diags := common.ListToModel(env.Spec.Zones)
	allDiags.Append(diags...)
	model.Zones = zones

	psc, diags := common.ListToModel(env.Spec.PrivateServiceConsumers)
	allDiags.Append(diags...)
	model.PrivateServiceConsumers = psc

	model.MetricsEndpoint = common.MetricsEndpointToModel(model.MetricsEndpoint, env.Spec.MetricsEndpoint.Enabled, env.Spec.MetricsEndpoint.SourceIPRanges)
	model.Datadog = common.DatadogToModel(model.Datadog, env.Spec.Datadog.Enabled, env.Spec.Datadog.Domain, env.Spec.Datadog.LogsEnabled, env.Spec.Datadog.MetricsEnabled)

	var labels []common.KeyValueModel
	for _, t := range env.Spec.Labels {
		labels = append(labels, common.KeyValueModel{
			Key:   types.StringValue(t.Key),
			Value: types.StringValue(t.Value),
		})
	}
	model.Labels = labels

	var peeringConnections []GCPEnvPeeringConnectionModel
	for _, p := range env.Spec.PeeringConnections {
		peeringConnections = append(peeringConnections, GCPEnvPeeringConnectionModel{
			ProjectID:   types.StringPointerValue(p.ProjectID),
			NetworkName: types.StringValue(p.NetworkName),
		})
	}
	model.PeeringConnections = peeringConnections

	var privateServiceConnections []GCPEnvPrivateServiceConnectionModel
	for _, c := range env.Spec.PrivateServiceConnections {
		privateServiceConnections = append(privateServiceConnections, GCPEnvPrivateServiceConnectionModel{
			Name:   types.StringValue(c.Name),
			Target: types.StringValue(c.Target),
			Alias:  types.StringPointerValue(c.Alias),
		})
	}
	model.PrivateServiceConnections = privateServiceConnections
	model.SpecRevision = types.Int64Value(env.SpecRevision)
	model.MFA = types.BoolValue(env.Spec.Mfa)
	model.ClickHouseClusters, diags = clickHouseClustersToModel(model.ClickHouseClusters, env.Spec.ClickHouseClusters)
	allDiags.Append(diags...)
	model.ClickHouseKeepers = clickHouseKeepersToModel(model.ClickHouseKeepers, env.Spec.ClickHouseKeepers)
	return allDiags
}

func loadBalancersToSDK(loadBalancers *LoadBalancersModel) *sdk.GCPEnvLoadBalancersSpecInput {
	if loadBalancers == nil {
		return nil
	}

	var public *sdk.GCPEnvLoadBalancerPublicSpecInput
	var internal *sdk.GCPEnvLoadBalancerInternalSpecInput

	if loadBalancers.Public != nil {
		public = &sdk.GCPEnvLoadBalancerPublicSpecInput{
			Enabled:        loadBalancers.Public.Enabled.ValueBoolPointer(),
			SourceIPRanges: common.ListStringToSDK(loadBalancers.Public.SourceIPRanges),
		}
	}

	if loadBalancers.Internal != nil {
		internal = &sdk.GCPEnvLoadBalancerInternalSpecInput{
			Enabled:        loadBalancers.Internal.Enabled.ValueBoolPointer(),
			SourceIPRanges: common.ListStringToSDK(loadBalancers.Internal.SourceIPRanges),
		}
	}

	return &sdk.GCPEnvLoadBalancersSpecInput{
		Public:   public,
		Internal: internal,
	}
}

func loadBalancersToModel(loadBalancers sdk.GCPEnvSpecFragment_LoadBalancers) *LoadBalancersModel {
	model := &LoadBalancersModel{}

	var publicSourceIpRanges []types.String
	for _, s := range loadBalancers.Public.SourceIPRanges {
		publicSourceIpRanges = append(publicSourceIpRanges, types.StringValue(s))
	}

	model.Public = &PublicLoadBalancerModel{
		Enabled:        types.BoolValue(loadBalancers.Public.Enabled),
		SourceIPRanges: publicSourceIpRanges,
	}

	var internalSourceIpRanges []types.String
	for _, s := range loadBalancers.Internal.SourceIPRanges {
		internalSourceIpRanges = append(internalSourceIpRanges, types.StringValue(s))
	}

	model.Internal = &InternalLoadBalancerModel{
		Enabled:        types.BoolValue(loadBalancers.Internal.Enabled),
		SourceIPRanges: internalSourceIpRanges,
	}

	return model
}

func nodeGroupsToSDK(ctx context.Context, nodeGroups []common.NodeGroupsModel) ([]*sdk.GCPEnvNodeGroupSpecInput, diag.Diagnostics) {
	var allDiags diag.Diagnostics
	var sdkNodeGroups []*sdk.GCPEnvNodeGroupSpecInput
	for _, np := range nodeGroups {
		var reservations []sdk.NodeReservation
		if !np.Reservations.IsUnknown() && !np.Reservations.IsNull() {
			diags := np.Reservations.ElementsAs(ctx, &reservations, false)
			allDiags.Append(diags...)
		}

		var zones []string
		if !np.Zones.IsUnknown() && !np.Zones.IsNull() {
			diags := np.Zones.ElementsAs(ctx, &zones, false)
			allDiags.Append(diags...)
		}

		sdkNodeGroups = append(sdkNodeGroups, &sdk.GCPEnvNodeGroupSpecInput{
			Name:            np.Name.ValueStringPointer(),
			NodeType:        np.NodeType.ValueString(),
			Zones:           zones,
			Reservations:    reservations,
			CapacityPerZone: np.CapacityPerZone.ValueInt64(),
		})
	}

	return sdkNodeGroups, allDiags
}

func reorderNodeGroupZones(ctx context.Context, model []common.NodeGroupsModel, items []*sdk.GCPEnvSpecFragment_NodeGroups) diag.Diagnostics {
	return common.ReorderNodeGroupZones(ctx, model, items,
		func(m common.NodeGroupsModel) string { return m.NodeType.ValueString() },
		func(s *sdk.GCPEnvSpecFragment_NodeGroups) string { return s.NodeType },
		func(m common.NodeGroupsModel) types.List { return m.Zones },
		func(s *sdk.GCPEnvSpecFragment_NodeGroups) *[]string { return &s.Zones },
	)
}

func nodeGroupsToModel(nodeGroups []*sdk.GCPEnvSpecFragment_NodeGroups) ([]common.NodeGroupsModel, diag.Diagnostics) {
	var allDiags diag.Diagnostics
	var modelNodeGroups []common.NodeGroupsModel
	for _, np := range nodeGroups {
		zones, diags := common.ListToModel(np.Zones)
		allDiags.Append(diags...)
		reservations, diags := common.ReservationsToModel(np.Reservations)
		allDiags.Append(diags...)

		modelNodeGroups = append(modelNodeGroups, common.NodeGroupsModel{
			Name:            types.StringValue(np.Name),
			NodeType:        types.StringValue(np.NodeType),
			Zones:           zones,
			Reservations:    reservations,
			CapacityPerZone: types.Int64Value(np.CapacityPerZone),
		})
	}

	return modelNodeGroups, allDiags
}
