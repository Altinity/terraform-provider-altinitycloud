package hosted_env

import (
	"context"

	common "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/common"
	hosted "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env_hosted/common"
	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type GCPEnvHostedModel struct {
	Id                        types.String                                  `tfsdk:"id"`
	Name                      types.String                                  `tfsdk:"name"`
	Region                    types.String                                  `tfsdk:"region"`
	CIDR                      types.String                                  `tfsdk:"cidr"`
	Zones                     types.List                                    `tfsdk:"zones"`
	CustomDomains             types.List                                    `tfsdk:"custom_domains"`
	LoadBalancers             *LoadBalancersModel                           `tfsdk:"load_balancers"`
	NodeGroups                []common.NodeGroupsModel                      `tfsdk:"node_groups"`
	MaintenanceWindows        []common.MaintenanceWindowModel               `tfsdk:"maintenance_windows"`
	PrivateServiceConsumers   types.List                                    `tfsdk:"private_service_consumers"`
	PrivateServiceConnections []PrivateServiceConnectionModel               `tfsdk:"private_service_connections"`
	MetricsEndpoint           *common.MetricsEndpointModel                  `tfsdk:"metrics_endpoint"`
	Datadog                   *common.DatadogModel                          `tfsdk:"datadog"`
	MFA                       types.Bool                                    `tfsdk:"mfa"`
	ClickHouseClusters        map[string]GCPEnvHostedClickHouseClusterModel `tfsdk:"clickhouse_clusters"`
	ClickHouseKeepers         map[string]GCPEnvHostedClickHouseKeeperModel  `tfsdk:"clickhouse_keepers"`

	SpecRevision types.Int64 `tfsdk:"spec_revision"`
}

// Split models: `timeouts`, the delete flags and `allow_clickhouse_data_loss` only exist on the resource schema and the framework requires an exact struct/schema match.
type GCPEnvHostedResourceModel struct {
	GCPEnvHostedModel
	ForceDestroy                 types.Bool     `tfsdk:"force_destroy"`
	ForceDestroyClusters         types.Bool     `tfsdk:"force_destroy_clusters"`
	SkipDeprovisionOnDestroy     types.Bool     `tfsdk:"skip_deprovision_on_destroy"`
	AllowDeleteWhileDisconnected types.Bool     `tfsdk:"allow_delete_while_disconnected"`
	AllowClickHouseDataLoss      types.Bool     `tfsdk:"allow_clickhouse_data_loss"`
	Timeouts                     timeouts.Value `tfsdk:"timeouts"`
}

func (m *GCPEnvHostedResourceModel) clickHouse() common.ClickHouseAttributes[GCPEnvHostedClickHouseClusterModel, GCPEnvHostedClickHouseKeeperModel] {
	return common.ClickHouseAttributes[GCPEnvHostedClickHouseClusterModel, GCPEnvHostedClickHouseKeeperModel]{
		AllowDataLoss: &m.AllowClickHouseDataLoss,
		SpecRevision:  &m.SpecRevision,
		Clusters:      &m.ClickHouseClusters,
		Keepers:       &m.ClickHouseKeepers,
	}
}

type GCPEnvHostedDataSourceModel struct {
	GCPEnvHostedModel
}

type LoadBalancersModel struct {
	Public *PublicLoadBalancerModel `tfsdk:"public"`
}

type PublicLoadBalancerModel struct {
	Enabled        types.Bool     `tfsdk:"enabled"`
	SourceIPRanges []types.String `tfsdk:"source_ip_ranges"`
}

type PrivateServiceConnectionModel struct {
	Name   types.String `tfsdk:"name"`
	Target types.String `tfsdk:"target"`
}

// prior is the update's starting state; it decides which ClickHouse entries are deleted and which are not resent.
// Unconfirmed entries may not exist despite being in prior, so they are resent whole.
func (e GCPEnvHostedModel) toSDK(ctx context.Context, prior *GCPEnvHostedModel, unconfirmed common.ClickHouseNames) (sdk.CreateGCPEnvHostedInput, sdk.UpdateGCPEnvHostedInput, diag.Diagnostics) {
	var allDiags diag.Diagnostics

	clickHouseClusters, diags := clickHouseClustersToSDK(ctx, e.ClickHouseClusters)
	allDiags.Append(diags...)
	clickHouseKeepers, diags := clickHouseKeepersToSDK(ctx, e.ClickHouseKeepers)
	allDiags.Append(diags...)
	var priorClusters map[string]GCPEnvHostedClickHouseClusterModel
	var priorKeepers map[string]GCPEnvHostedClickHouseKeeperModel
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

	zones, diags := hosted.OptionalListToSDK(ctx, e.Zones)
	allDiags.Append(diags...)
	customDomains, diags := hosted.OptionalListToSDK(ctx, e.CustomDomains)
	allDiags.Append(diags...)
	privateServiceConsumers, diags := hosted.OptionalListToSDK(ctx, e.PrivateServiceConsumers)
	allDiags.Append(diags...)

	var privateServiceConnections []*sdk.GCPEnvHostedPrivateServiceConnectionSpecInput
	for _, c := range e.PrivateServiceConnections {
		privateServiceConnections = append(privateServiceConnections, &sdk.GCPEnvHostedPrivateServiceConnectionSpecInput{
			Name:   c.Name.ValueString(),
			Target: c.Target.ValueString(),
		})
	}

	nodeGroups, diags := nodeGroupsToSDK(ctx, e.NodeGroups)
	allDiags.Append(diags...)

	loadBalancers := loadBalancersToSDK(e.LoadBalancers)
	maintenanceWindows := common.MaintenanceWindowsToSDK(e.MaintenanceWindows)
	metricsEndpoint := common.MetricsEndpointToSDK(e.MetricsEndpoint)
	datadog := common.DatadogToSDK(e.Datadog)

	create := sdk.CreateGCPEnvHostedInput{
		Name: e.Name.ValueString(),
		Spec: &sdk.CreateGCPEnvHostedSpecInput{
			Region:                    e.Region.ValueString(),
			Zones:                     zones,
			CustomDomains:             customDomains,
			LoadBalancers:             loadBalancers,
			NodeGroups:                nodeGroups,
			MaintenanceWindows:        maintenanceWindows,
			PrivateServiceConsumers:   privateServiceConsumers,
			PrivateServiceConnections: privateServiceConnections,
			MetricsEndpoint:           metricsEndpoint,
			Datadog:                   datadog,
			Mfa:                       e.MFA.ValueBoolPointer(),
			ClickHouseClusters:        clickHouseClusters,
			ClickHouseKeepers:         clickHouseKeepers,
		},
	}

	strategy := sdk.UpdateStrategyReplace
	update := sdk.UpdateGCPEnvHostedInput{
		Name:           e.Name.ValueString(),
		UpdateStrategy: &strategy,
		Spec: &sdk.UpdateGCPEnvHostedSpecInput{
			Zones:                     zones,
			CustomDomains:             customDomains,
			LoadBalancers:             loadBalancers,
			NodeGroups:                nodeGroups,
			MaintenanceWindows:        maintenanceWindows,
			PrivateServiceConsumers:   privateServiceConsumers,
			PrivateServiceConnections: privateServiceConnections,
			MetricsEndpoint:           metricsEndpoint,
			Datadog:                   datadog,
			Mfa:                       e.MFA.ValueBoolPointer(),
			ClickHouseClustersPatch:   clickHouseClustersPatch(updateClusters, priorClusterInputs, common.ClickHouseNamesToDelete(priorClusters, e.ClickHouseClusters)),
			ClickHouseKeepersPatch:    clickHouseKeepersPatch(clickHouseKeepers, priorKeeperInputs, common.ClickHouseNamesToDelete(priorKeepers, e.ClickHouseKeepers)),
		},
	}

	return create, update, allDiags
}

// Reorders API lists into config order before mapping, so a reshuffled response is not a diff.
func (model *GCPEnvHostedModel) applySpec(ctx context.Context, name string, spec *sdk.GCPEnvHostedSpecFragment, specRevision int64) diag.Diagnostics {
	var allDiags diag.Diagnostics
	if spec == nil {
		allDiags.AddError("Empty environment spec", "The API returned an environment without a spec.")
		return allDiags
	}

	nodeGroupSpecKey := func(s *sdk.GCPEnvHostedSpecFragment_NodeGroups) string { return s.Name }
	spec.NodeGroups = common.ReorderByKey(model.NodeGroups, spec.NodeGroups, hosted.ZonesNodeGroupKey, nodeGroupSpecKey)
	allDiags.Append(common.ReorderNodeGroupZones(ctx, model.NodeGroups, spec.NodeGroups,
		hosted.ZonesNodeGroupKey,
		nodeGroupSpecKey,
		func(m common.NodeGroupsModel) types.List { return m.Zones },
		func(s *sdk.GCPEnvHostedSpecFragment_NodeGroups) *[]string { return &s.Zones },
	)...)
	spec.MaintenanceWindows = common.ReorderByKey(model.MaintenanceWindows, spec.MaintenanceWindows,
		func(m common.MaintenanceWindowModel) string { return m.Name.ValueString() },
		func(s *sdk.GCPEnvHostedSpecFragment_MaintenanceWindows) string { return s.Name },
	)

	zones, diags := common.ReorderList(ctx, model.Zones, spec.Zones)
	allDiags.Append(diags...)
	consumers, diags := common.ReorderList(ctx, model.PrivateServiceConsumers, spec.PrivateServiceConsumers)
	allDiags.Append(diags...)

	model.Name = types.StringValue(name)
	model.SpecRevision = types.Int64Value(specRevision)
	model.MFA = types.BoolValue(spec.Mfa)
	model.Region = types.StringValue(spec.Region)
	model.CIDR = types.StringValue(spec.Cidr)

	model.Zones, diags = common.ListToModel(zones)
	allDiags.Append(diags...)
	model.CustomDomains, diags = hosted.OptionalListToModel(model.CustomDomains, spec.CustomDomains)
	allDiags.Append(diags...)
	model.PrivateServiceConsumers, diags = hosted.OptionalListToModel(model.PrivateServiceConsumers, consumers)
	allDiags.Append(diags...)
	model.NodeGroups, diags = nodeGroupsToModel(spec.NodeGroups)
	allDiags.Append(diags...)

	model.LoadBalancers = loadBalancersToModel(spec.LoadBalancers)
	model.MaintenanceWindows = common.MaintenanceWindowsToModel(spec.MaintenanceWindows)
	model.PrivateServiceConnections = privateServiceConnectionsToModel(spec.PrivateServiceConnections)
	model.MetricsEndpoint = common.MetricsEndpointToModel(model.MetricsEndpoint, spec.MetricsEndpoint.Enabled, spec.MetricsEndpoint.SourceIPRanges)
	model.Datadog = common.DatadogToModel(model.Datadog, spec.Datadog.Enabled, spec.Datadog.Domain, spec.Datadog.LogsEnabled, spec.Datadog.MetricsEnabled)
	model.ClickHouseClusters, diags = clickHouseClustersToModel(model.ClickHouseClusters, spec.ClickHouseClusters)
	allDiags.Append(diags...)
	model.ClickHouseKeepers = clickHouseKeepersToModel(model.ClickHouseKeepers, spec.ClickHouseKeepers)

	return allDiags
}

func loadBalancersToSDK(loadBalancers *LoadBalancersModel) *sdk.GCPEnvHostedLoadBalancersSpecInput {
	if loadBalancers == nil {
		return nil
	}

	var public *sdk.GCPEnvHostedLoadBalancerPublicSpecInput
	if loadBalancers.Public != nil {
		public = &sdk.GCPEnvHostedLoadBalancerPublicSpecInput{
			Enabled:        loadBalancers.Public.Enabled.ValueBoolPointer(),
			SourceIPRanges: common.ListStringToSDK(loadBalancers.Public.SourceIPRanges),
		}
	}

	return &sdk.GCPEnvHostedLoadBalancersSpecInput{Public: public}
}

func loadBalancersToModel(loadBalancers sdk.GCPEnvHostedSpecFragment_LoadBalancers) *LoadBalancersModel {
	return &LoadBalancersModel{
		Public: &PublicLoadBalancerModel{
			Enabled:        types.BoolValue(loadBalancers.Public.Enabled),
			SourceIPRanges: common.ListStringToModel(loadBalancers.Public.SourceIPRanges),
		},
	}
}

func nodeGroupsToSDK(ctx context.Context, nodeGroups []common.NodeGroupsModel) ([]*sdk.GCPEnvHostedNodeGroupSpecInput, diag.Diagnostics) {
	var allDiags diag.Diagnostics
	var sdkNodeGroups []*sdk.GCPEnvHostedNodeGroupSpecInput
	for _, ng := range nodeGroups {
		var reservations []sdk.NodeReservation
		if !ng.Reservations.IsUnknown() && !ng.Reservations.IsNull() {
			allDiags.Append(ng.Reservations.ElementsAs(ctx, &reservations, false)...)
		}

		zones, diags := hosted.OptionalListToSDK(ctx, ng.Zones)
		allDiags.Append(diags...)

		sdkNodeGroups = append(sdkNodeGroups, &sdk.GCPEnvHostedNodeGroupSpecInput{
			Name:            ng.Name.ValueStringPointer(),
			NodeType:        ng.NodeType.ValueString(),
			Zones:           zones,
			Reservations:    reservations,
			CapacityPerZone: ng.CapacityPerZone.ValueInt64(),
		})
	}

	return sdkNodeGroups, allDiags
}

func nodeGroupsToModel(nodeGroups []*sdk.GCPEnvHostedSpecFragment_NodeGroups) ([]common.NodeGroupsModel, diag.Diagnostics) {
	var allDiags diag.Diagnostics
	var models []common.NodeGroupsModel
	for _, ng := range nodeGroups {
		zones, diags := common.ListToModel(ng.Zones)
		allDiags.Append(diags...)
		reservations, diags := common.ReservationsToModel(ng.Reservations)
		allDiags.Append(diags...)

		models = append(models, common.NodeGroupsModel{
			Name:            types.StringValue(ng.Name),
			NodeType:        types.StringValue(ng.NodeType),
			Zones:           zones,
			Reservations:    reservations,
			CapacityPerZone: types.Int64Value(ng.CapacityPerZone),
		})
	}

	return models, allDiags
}

func privateServiceConnectionsToModel(input []*sdk.GCPEnvHostedSpecFragment_PrivateServiceConnections) []PrivateServiceConnectionModel {
	var connections []PrivateServiceConnectionModel
	for _, c := range input {
		connections = append(connections, PrivateServiceConnectionModel{
			Name:   types.StringValue(c.Name),
			Target: types.StringValue(c.Target),
		})
	}

	return connections
}
