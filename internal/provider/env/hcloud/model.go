package env

import (
	"context"

	common "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/common"
	"github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type HCloudEnvModel struct {
	Id                    types.String                    `tfsdk:"id"`
	Name                  types.String                    `tfsdk:"name"`
	HCloudTokenEnc        types.String                    `tfsdk:"hcloud_token_enc"`
	CustomDomain          types.String                    `tfsdk:"custom_domain"`
	CustomDomains         types.List                      `tfsdk:"custom_domains"`
	NodeGroups            []NodeGroupsModel               `tfsdk:"node_groups"`
	NetworkZone           types.String                    `tfsdk:"network_zone"`
	CIDR                  types.String                    `tfsdk:"cidr"`
	Locations             types.List                      `tfsdk:"locations"`
	LoadBalancers         *LoadBalancersModel             `tfsdk:"load_balancers"`
	LoadBalancingStrategy types.String                    `tfsdk:"load_balancing_strategy"`
	MaintenanceWindows    []common.MaintenanceWindowModel `tfsdk:"maintenance_windows"`
	WireguardPeers        []WireguardPeers                `tfsdk:"wireguard_peers"`
	MetricsEndpoint       *common.MetricsEndpointModel    `tfsdk:"metrics_endpoint"`
	Datadog               *common.DatadogModel            `tfsdk:"datadog"`
	MFA                   types.Bool                      `tfsdk:"mfa"`

	SpecRevision types.Int64 `tfsdk:"spec_revision"`
}

// Split models: `timeouts` and the delete flags only exist on the resource schema and the framework requires an exact struct/schema match.
type HCloudEnvResourceModel struct {
	HCloudEnvModel
	ForceDestroy                 types.Bool     `tfsdk:"force_destroy"`
	ForceDestroyClusters         types.Bool     `tfsdk:"force_destroy_clusters"`
	SkipDeprovisionOnDestroy     types.Bool     `tfsdk:"skip_deprovision_on_destroy"`
	AllowDeleteWhileDisconnected types.Bool     `tfsdk:"allow_delete_while_disconnected"`
	Timeouts                     timeouts.Value `tfsdk:"timeouts"`
}

type HCloudEnvDataSourceModel struct {
	HCloudEnvModel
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

type NodeGroupsModel struct {
	Name                types.String `tfsdk:"name"`
	NodeType            types.String `tfsdk:"node_type"`
	CapacityPerLocation types.Int64  `tfsdk:"capacity_per_location"`
	Locations           types.List   `tfsdk:"locations"`
	Reservations        types.Set    `tfsdk:"reservations"`
}

type WireguardPeers struct {
	PublicKey  types.String `tfsdk:"public_key"`
	AllowedIPs types.List   `tfsdk:"allowed_ips"`
	Endpoint   types.String `tfsdk:"endpoint"`
}

func (e HCloudEnvModel) toSDK(ctx context.Context) (client.CreateHCloudEnvInput, client.UpdateHCloudEnvInput, diag.Diagnostics) {
	var locations []string
	var allDiags diag.Diagnostics
	if !e.Locations.IsUnknown() && !e.Locations.IsNull() {
		diags := e.Locations.ElementsAs(ctx, &locations, false)
		allDiags.Append(diags...)
	}

	wireguardPeers, diags := wireguardPeersToSDK(ctx, e.WireguardPeers)
	allDiags.Append(diags...)

	maintenanceWindows := common.MaintenanceWindowsToSDK(e.MaintenanceWindows)
	LoadBalancers := loadBalancersToSDK(e.LoadBalancers)

	nodeGroups, diags := nodeGroupsToSDK(ctx, e.NodeGroups)
	allDiags.Append(diags...)

	loadBalancingStrategy := (*client.LoadBalancingStrategy)(e.LoadBalancingStrategy.ValueStringPointer())
	metricsEndpoint := common.MetricsEndpointToSDK(e.MetricsEndpoint)
	datadog := common.DatadogToSDK(e.Datadog)
	cloudConnect := false
	customDomain, customDomains, diags := common.CustomDomainsToSDK(ctx, e.CustomDomain, e.CustomDomains)
	allDiags.Append(diags...)

	create := client.CreateHCloudEnvInput{
		Name: e.Name.ValueString(),
		Spec: &client.CreateHCloudEnvSpecInput{
			HcloudTokenEnc:        e.HCloudTokenEnc.ValueString(),
			CustomDomain:          customDomain,
			CustomDomains:         customDomains,
			NodeGroups:            nodeGroups,
			NetworkZone:           e.NetworkZone.ValueString(),
			Cidr:                  e.CIDR.ValueString(),
			Locations:             locations,
			LoadBalancingStrategy: loadBalancingStrategy,
			LoadBalancers:         LoadBalancers,
			MaintenanceWindows:    maintenanceWindows,
			CloudConnect:          &cloudConnect,
			WireguardPeers:        wireguardPeers,
			MetricsEndpoint:       metricsEndpoint,
			Datadog:               datadog,
			Mfa:                   e.MFA.ValueBoolPointer(),
		},
	}

	strategy := client.UpdateStrategyReplace
	update := client.UpdateHCloudEnvInput{
		Name:           e.Name.ValueString(),
		UpdateStrategy: &strategy,
		Spec: &client.UpdateHCloudEnvSpecInput{
			HcloudTokenEnc:        e.HCloudTokenEnc.ValueStringPointer(),
			CustomDomain:          customDomain,
			CustomDomains:         customDomains,
			NodeGroups:            nodeGroups,
			LoadBalancingStrategy: loadBalancingStrategy,
			LoadBalancers:         LoadBalancers,
			MaintenanceWindows:    maintenanceWindows,
			WireguardPeers:        wireguardPeers,
			MetricsEndpoint:       metricsEndpoint,
			Datadog:               datadog,
			Mfa:                   e.MFA.ValueBoolPointer(),
		},
	}

	return create, update, allDiags
}

func (model *HCloudEnvModel) toModel(env client.GetHCloudEnv_HcloudEnv) diag.Diagnostics {
	var allDiags diag.Diagnostics

	model.Name = types.StringValue(env.Name)
	model.NetworkZone = types.StringValue(env.Spec.NetworkZone)
	customDomain, customDomains, diags := common.CustomDomainsToModel(model.CustomDomains, env.Spec.CustomDomain, env.Spec.CustomDomains)
	allDiags.Append(diags...)
	model.CustomDomain = customDomain
	model.CustomDomains = customDomains
	model.CIDR = types.StringValue(env.Spec.Cidr)
	model.LoadBalancingStrategy = types.StringValue(string(env.Spec.LoadBalancingStrategy))
	model.LoadBalancers = loadBalancersToModel(env.Spec.LoadBalancers)

	nodeGroups, diags := nodeGroupsToModel(env.Spec.NodeGroups)
	allDiags.Append(diags...)
	model.NodeGroups = nodeGroups

	// Reorder maintenance windows the API may return out of config order, to avoid drift.
	env.Spec.MaintenanceWindows = common.ReorderByKey(model.MaintenanceWindows, env.Spec.MaintenanceWindows,
		func(m common.MaintenanceWindowModel) string { return m.Name.ValueString() },
		func(s *client.HCloudEnvSpecFragment_MaintenanceWindows) string { return s.Name },
	)
	model.MaintenanceWindows = common.MaintenanceWindowsToModel(env.Spec.MaintenanceWindows)

	locations, diags := common.ListToModel(env.Spec.Locations)
	allDiags.Append(diags...)
	model.Locations = locations

	env.Spec.WireguardPeers = common.ReorderByKey(model.WireguardPeers, env.Spec.WireguardPeers,
		func(m WireguardPeers) string { return m.PublicKey.ValueString() },
		func(s *client.HCloudEnvSpecFragment_WireguardPeers) string { return s.PublicKey },
	)
	wireguardPeers, diags := wireguardPeersToModel(env.Spec.WireguardPeers)
	allDiags.Append(diags...)
	model.WireguardPeers = wireguardPeers

	model.MetricsEndpoint = common.MetricsEndpointToModel(model.MetricsEndpoint, env.Spec.MetricsEndpoint.Enabled, env.Spec.MetricsEndpoint.SourceIPRanges)
	model.Datadog = common.DatadogToModel(model.Datadog, env.Spec.Datadog.Enabled, env.Spec.Datadog.Domain, env.Spec.Datadog.LogsEnabled, env.Spec.Datadog.MetricsEnabled)
	model.SpecRevision = types.Int64Value(env.SpecRevision)
	model.MFA = types.BoolValue(env.Spec.Mfa)

	return allDiags
}

func loadBalancersToSDK(loadBalancers *LoadBalancersModel) *client.HCloudEnvLoadBalancersSpecInput {
	if loadBalancers == nil {
		return nil
	}

	var public *client.HCloudEnvLoadBalancerPublicSpecInput
	var internal *client.HCloudEnvLoadBalancerInternalSpecInput

	if loadBalancers.Public != nil {
		public = &client.HCloudEnvLoadBalancerPublicSpecInput{
			Enabled:        loadBalancers.Public.Enabled.ValueBoolPointer(),
			SourceIPRanges: common.ListStringToSDK(loadBalancers.Public.SourceIPRanges),
		}
	}

	if loadBalancers.Internal != nil {
		internal = &client.HCloudEnvLoadBalancerInternalSpecInput{
			Enabled:        loadBalancers.Internal.Enabled.ValueBoolPointer(),
			SourceIPRanges: common.ListStringToSDK(loadBalancers.Internal.SourceIPRanges),
		}
	}

	return &client.HCloudEnvLoadBalancersSpecInput{
		Public:   public,
		Internal: internal,
	}
}

func loadBalancersToModel(loadBalancers client.HCloudEnvSpecFragment_LoadBalancers) *LoadBalancersModel {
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

func nodeGroupsToSDK(ctx context.Context, nodeGroups []NodeGroupsModel) ([]*client.HCloudEnvNodeGroupSpecInput, diag.Diagnostics) {
	var allDiags diag.Diagnostics
	var sdkNodeGroups []*client.HCloudEnvNodeGroupSpecInput
	for _, np := range nodeGroups {
		var reservations []client.NodeReservation
		if !np.Reservations.IsUnknown() && !np.Reservations.IsNull() {
			diags := np.Reservations.ElementsAs(ctx, &reservations, false)
			allDiags.Append(diags...)
		}

		var locations []string
		if !np.Locations.IsUnknown() && !np.Locations.IsNull() {
			diags := np.Locations.ElementsAs(ctx, &locations, false)
			allDiags.Append(diags...)
		}

		sdkNodeGroups = append(sdkNodeGroups, &client.HCloudEnvNodeGroupSpecInput{
			Name:                np.Name.ValueStringPointer(),
			NodeType:            np.NodeType.ValueString(),
			Locations:           locations,
			Reservations:        reservations,
			CapacityPerLocation: np.CapacityPerLocation.ValueInt64(),
		})
	}

	return sdkNodeGroups, allDiags
}

func wireguardPeersToSDK(ctx context.Context, peers []WireguardPeers) ([]*client.HCloudEnvWireguardPeerSpecInput, diag.Diagnostics) {
	var allDiags diag.Diagnostics
	var sdkPeers []*client.HCloudEnvWireguardPeerSpecInput
	for _, p := range peers {
		var allowedIPs []string
		if !p.AllowedIPs.IsUnknown() && !p.AllowedIPs.IsNull() {
			diags := p.AllowedIPs.ElementsAs(ctx, &allowedIPs, false)
			allDiags.Append(diags...)
		}

		sdkPeers = append(sdkPeers, &client.HCloudEnvWireguardPeerSpecInput{
			PublicKey:  p.PublicKey.ValueString(),
			AllowedIPs: allowedIPs,
			Endpoint:   p.Endpoint.ValueString(),
		})
	}

	return sdkPeers, allDiags
}

func reorderNodeGroupLocations(ctx context.Context, model []NodeGroupsModel, items []*client.HCloudEnvSpecFragment_NodeGroups) diag.Diagnostics {
	return common.ReorderNodeGroupZones(ctx, model, items,
		func(m NodeGroupsModel) string { return m.NodeType.ValueString() },
		func(s *client.HCloudEnvSpecFragment_NodeGroups) string { return s.NodeType },
		func(m NodeGroupsModel) types.List { return m.Locations },
		func(s *client.HCloudEnvSpecFragment_NodeGroups) *[]string { return &s.Locations },
	)
}

func nodeGroupsToModel(nodeGroups []*client.HCloudEnvSpecFragment_NodeGroups) ([]NodeGroupsModel, diag.Diagnostics) {
	var allDiags diag.Diagnostics
	var modelNodeGroups []NodeGroupsModel
	for _, np := range nodeGroups {
		locations, diags := common.ListToModel(np.Locations)
		allDiags.Append(diags...)
		reservations, diags := common.ReservationsToModel(np.Reservations)
		allDiags.Append(diags...)

		modelNodeGroups = append(modelNodeGroups, NodeGroupsModel{
			Name:                types.StringValue(np.Name),
			NodeType:            types.StringValue(np.NodeType),
			Locations:           locations,
			Reservations:        reservations,
			CapacityPerLocation: types.Int64Value(np.CapacityPerLocation),
		})
	}

	return modelNodeGroups, allDiags
}

func wireguardPeersToModel(input []*client.HCloudEnvSpecFragment_WireguardPeers) ([]WireguardPeers, diag.Diagnostics) {
	var allDiags diag.Diagnostics
	var peers []WireguardPeers
	for _, p := range input {
		allowedIPs, diags := common.ListToModel(p.AllowedIPs)
		allDiags.Append(diags...)

		peers = append(peers, WireguardPeers{
			PublicKey:  types.StringValue(p.PublicKey),
			AllowedIPs: allowedIPs,
			Endpoint:   types.StringValue(p.Endpoint),
		})
	}

	return peers, allDiags
}
