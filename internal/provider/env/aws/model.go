package env

import (
	"context"

	common "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/common"
	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type AWSEnvModel struct {
	Id                           types.String                            `tfsdk:"id"`
	Name                         types.String                            `tfsdk:"name"`
	CustomDomain                 types.String                            `tfsdk:"custom_domain"`
	CustomDomains                types.List                              `tfsdk:"custom_domains"`
	LoadBalancingStrategy        types.String                            `tfsdk:"load_balancing_strategy"`
	Region                       types.String                            `tfsdk:"region"`
	PermissionsBoundaryPolicyArn types.String                            `tfsdk:"permissions_boundary_policy_arn"`
	ResourcePrefix               types.String                            `tfsdk:"resource_prefix"`
	KmsKeyArn                    types.String                            `tfsdk:"kms_key_arn"`
	NAT                          types.Bool                              `tfsdk:"nat"`
	CIDR                         types.String                            `tfsdk:"cidr"`
	AWSAccountID                 types.String                            `tfsdk:"aws_account_id"`
	Zones                        types.List                              `tfsdk:"zones"`
	LoadBalancers                *LoadBalancersModel                     `tfsdk:"load_balancers"`
	NodeGroups                   []common.NodeGroupsModel                `tfsdk:"node_groups"`
	PeeringConnections           []AWSEnvPeeringConnectionModel          `tfsdk:"peering_connections"`
	Endpoints                    []AWSEnvEndpointModel                   `tfsdk:"endpoints"`
	Tags                         []common.KeyValueModel                  `tfsdk:"tags"`
	CloudConnect                 types.Bool                              `tfsdk:"cloud_connect"`
	MaintenanceWindows           []common.MaintenanceWindowModel         `tfsdk:"maintenance_windows"`
	ExternalBuckets              []AWSEnvExternalBucketModel             `tfsdk:"external_buckets"`
	AssumableRoles               []common.AssumableRoleModel             `tfsdk:"assumable_roles"`
	Backups                      *AWSEnvBackupsModel                     `tfsdk:"backups"`
	Iceberg                      *AWSEnvIcebergModel                     `tfsdk:"iceberg"`
	MetricsEndpoint              *common.MetricsEndpointModel            `tfsdk:"metrics_endpoint"`
	Datadog                      *common.DatadogModel                    `tfsdk:"datadog"`
	EksLogging                   types.Bool                              `tfsdk:"eks_logging"`
	MFA                          types.Bool                              `tfsdk:"mfa"`
	EksAccessEntries             []AWSEnvEKSAccessEntryModel             `tfsdk:"eks_access_entries"`
	ClickHouseClusters           map[string]AWSEnvClickHouseClusterModel `tfsdk:"clickhouse_clusters"`
	ClickHouseKeepers            map[string]AWSEnvClickHouseKeeperModel  `tfsdk:"clickhouse_keepers"`

	SpecRevision types.Int64 `tfsdk:"spec_revision"`
}

// Split models: `timeouts`, the delete flags and `allow_clickhouse_data_loss` only exist on the resource schema and the framework requires an exact struct/schema match.
type AWSEnvResourceModel struct {
	AWSEnvModel
	ForceDestroy                 types.Bool     `tfsdk:"force_destroy"`
	ForceDestroyClusters         types.Bool     `tfsdk:"force_destroy_clusters"`
	SkipDeprovisionOnDestroy     types.Bool     `tfsdk:"skip_deprovision_on_destroy"`
	AllowDeleteWhileDisconnected types.Bool     `tfsdk:"allow_delete_while_disconnected"`
	AllowClickHouseDataLoss      types.Bool     `tfsdk:"allow_clickhouse_data_loss"`
	Timeouts                     timeouts.Value `tfsdk:"timeouts"`
}

type AWSEnvDataSourceModel struct {
	AWSEnvModel
}

type LoadBalancersModel struct {
	Public   *PublicLoadBalancerModel   `tfsdk:"public"`
	Internal *InternalLoadBalancerModel `tfsdk:"internal"`
}

type PublicLoadBalancerModel struct {
	Enabled        types.Bool     `tfsdk:"enabled"`
	SourceIPRanges []types.String `tfsdk:"source_ip_ranges"`
	CrossZone      types.Bool     `tfsdk:"cross_zone"`
}

type InternalLoadBalancerModel struct {
	Enabled                          types.Bool     `tfsdk:"enabled"`
	SourceIPRanges                   []types.String `tfsdk:"source_ip_ranges"`
	CrossZone                        types.Bool     `tfsdk:"cross_zone"`
	EndpointServiceAllowedPrincipals []types.String `tfsdk:"endpoint_service_allowed_principals"`
	EndpointServiceSupportedRegions  []types.String `tfsdk:"endpoint_service_supported_regions"`
}

type AWSEnvEndpointModel struct {
	ServiceName types.String `tfsdk:"service_name"`
	Alias       types.String `tfsdk:"alias"`
	PrivateDNS  types.Bool   `tfsdk:"private_dns"`
}

type AWSEnvPeeringConnectionModel struct {
	AWSAccountID types.String `tfsdk:"aws_account_id"`
	VpcID        types.String `tfsdk:"vpc_id"`
	VpcRegion    types.String `tfsdk:"vpc_region"`
}

type AWSEnvExternalBucketModel struct {
	Name      types.String `tfsdk:"name"`
	KmsKeyArn types.String `tfsdk:"kms_key_arn"`
}

type AWSEnvEKSAccessEntryModel struct {
	PrincipalArn types.String `tfsdk:"principal_arn"`
	AccessLevel  types.String `tfsdk:"access_level"`
}

type AWSEnvBackupsModel struct {
	CustomBucket *AWSEnvCustomBucketModel `tfsdk:"custom_bucket"`
}

type AWSEnvCustomBucketModel struct {
	Name    types.String `tfsdk:"name"`
	Region  types.String `tfsdk:"region"`
	RoleArn types.String `tfsdk:"role_arn"`
}

type AWSEnvIcebergModel struct {
	Catalogs []AWSEnvIcebergCatalogModel `tfsdk:"catalogs"`
}

type AWSEnvIcebergCatalogModel struct {
	Name                   types.String                          `tfsdk:"name"`
	Type                   types.String                          `tfsdk:"type"`
	AnonymousAccessEnabled types.Bool                            `tfsdk:"anonymous_access_enabled"`
	Maintenance            *AWSEnvIcebergCatalogMaintenanceModel `tfsdk:"maintenance"`
	Watches                []AWSEnvIcebergCatalogWatchModel      `tfsdk:"watches"`
}

type AWSEnvIcebergCatalogMaintenanceModel struct {
	Enabled types.Bool `tfsdk:"enabled"`
}

type AWSEnvIcebergCatalogWatchModel struct {
	Table                        types.String   `tfsdk:"table"`
	PathsRelativeToTableLocation []types.String `tfsdk:"paths_relative_to_table_location"`
}

// Name-keyed maps: Terraform pairs map entries with prior state by key, where list entries pair by index.
type AWSEnvClickHouseClusterModel struct {
	Image          types.String                              `tfsdk:"image"`
	InstanceType   types.String                              `tfsdk:"instance_type"`
	Zones          types.List                                `tfsdk:"zones"`
	Shards         types.Int64                               `tfsdk:"shards"`
	Replicas       types.Int64                               `tfsdk:"replicas"`
	Stopped        types.Bool                                `tfsdk:"stopped"`
	Keeper         types.String                              `tfsdk:"keeper"`
	Disk           *AWSEnvClickHouseClusterDiskModel         `tfsdk:"disk"`
	ExtraDisks     map[string]AWSEnvClickHouseNamedDiskModel `tfsdk:"extra_disks"`
	Users          map[string]AWSEnvClickHouseUserModel      `tfsdk:"users"`
	Profiles       map[string]AWSEnvClickHouseProfileModel   `tfsdk:"profiles"`
	Quotas         map[string]common.ClickHouseQuotaModel    `tfsdk:"quotas"`
	ServerSettings []AWSEnvClickHouseServerSettingModel      `tfsdk:"server_settings"`
}

type AWSEnvClickHouseKeeperModel struct {
	InstanceType types.String                     `tfsdk:"instance_type"`
	Zones        types.List                       `tfsdk:"zones"`
	Replicas     types.Int64                      `tfsdk:"replicas"`
	Stopped      types.Bool                       `tfsdk:"stopped"`
	Disk         *AWSEnvClickHouseKeeperDiskModel `tfsdk:"disk"`
}

type AWSEnvClickHouseClusterDiskModel struct {
	SizeGiB        types.Int64 `tfsdk:"size_in_gib"`
	Iops           types.Int64 `tfsdk:"iops"`
	ThroughputMiBs types.Int64 `tfsdk:"throughput_in_mibps"`
}

type AWSEnvClickHouseKeeperDiskModel struct {
	SizeGiB        types.Int64 `tfsdk:"size_in_gib"`
	Iops           types.Int64 `tfsdk:"iops"`
	ThroughputMiBs types.Int64 `tfsdk:"throughput_in_mibps"`
}

type AWSEnvClickHouseNamedDiskModel struct {
	SizeGiB        types.Int64 `tfsdk:"size_in_gib"`
	Iops           types.Int64 `tfsdk:"iops"`
	ThroughputMiBs types.Int64 `tfsdk:"throughput_in_mibps"`
}

type AWSEnvClickHouseProfileModel struct {
	Settings []AWSEnvClickHouseProfileSettingModel `tfsdk:"settings"`
}

type AWSEnvClickHouseProfileSettingModel struct {
	Key   types.String `tfsdk:"key"`
	Value types.String `tfsdk:"value"`
}

type AWSEnvClickHouseServerSettingModel struct {
	Key   types.String `tfsdk:"key"`
	Value types.String `tfsdk:"value"`
}

type AWSEnvClickHouseUserModel struct {
	Profile                     types.String                       `tfsdk:"profile"`
	Quota                       types.String                       `tfsdk:"quota"`
	Networks                    *AWSEnvClickHouseUserNetworksModel `tfsdk:"networks"`
	AccessManagement            types.Bool                         `tfsdk:"access_management"`
	NamedCollectionControl      types.Bool                         `tfsdk:"named_collection_control"`
	ShowNamedCollectionsSecrets types.Bool                         `tfsdk:"show_named_collections_secrets"`
	Databases                   types.List                         `tfsdk:"databases"`
	Grants                      types.List                         `tfsdk:"grants"`
	Password                    *AWSEnvClickHouseUserPasswordModel `tfsdk:"password"`
}

type AWSEnvClickHouseUserNetworksModel struct {
	Ips types.List `tfsdk:"ips"`
}

// `enc_value` is write-only, like datadog's enc_api_key: the API never returns it.
type AWSEnvClickHouseUserPasswordModel struct {
	Type     types.String `tfsdk:"type"`
	EncValue types.String `tfsdk:"enc_value"`
}

// prior is the update's starting state; it decides which ClickHouse entries are deleted and which are not resent.
// Unconfirmed entries may not exist despite being in prior, so they are resent whole.
func (e AWSEnvModel) toSDK(ctx context.Context, prior *AWSEnvModel, unconfirmed common.ClickHouseNames) (sdk.CreateAWSEnvInput, sdk.UpdateAWSEnvInput, diag.Diagnostics) {
	var zones []string
	var allDiags diag.Diagnostics
	if !e.Zones.IsUnknown() && !e.Zones.IsNull() {
		diags := e.Zones.ElementsAs(ctx, &zones, false)
		allDiags.Append(diags...)
	}

	clickHouseClusters, diags := clickHouseClustersToSDK(ctx, e.ClickHouseClusters)
	allDiags.Append(diags...)
	clickHouseKeepers, diags := clickHouseKeepersToSDK(ctx, e.ClickHouseKeepers)
	allDiags.Append(diags...)
	var priorClusters map[string]AWSEnvClickHouseClusterModel
	var priorKeepers map[string]AWSEnvClickHouseKeeperModel
	if prior != nil {
		priorClusters, priorKeepers = prior.ClickHouseClusters, prior.ClickHouseKeepers
	}
	confirmedClusters := common.WithoutNames(priorClusters, unconfirmed.Clusters)
	updateClusters, diags := clickHouseClustersToSDK(ctx, withoutUnchangedPasswords(e.ClickHouseClusters, confirmedClusters))
	allDiags.Append(diags...)
	priorClusterInputs, diags := clickHouseClustersToSDK(ctx, withoutUnchangedPasswords(confirmedClusters, confirmedClusters))
	allDiags.Append(diags...)
	priorKeeperInputs, diags := clickHouseKeepersToSDK(ctx, common.WithoutNames(priorKeepers, unconfirmed.Keepers))
	allDiags.Append(diags...)

	var peeringConnections []*sdk.AWSEnvPeeringConnectionSpecInput
	for _, p := range e.PeeringConnections {
		peeringConnections = append(peeringConnections, &sdk.AWSEnvPeeringConnectionSpecInput{
			AWSAccountID: p.AWSAccountID.ValueStringPointer(),
			VpcID:        p.VpcID.ValueString(),
			VpcRegion:    p.VpcRegion.ValueStringPointer(),
		})
	}

	var endpoints []*sdk.AWSEnvEndpointSpecInput
	for _, e := range e.Endpoints {
		endpoints = append(endpoints, &sdk.AWSEnvEndpointSpecInput{
			ServiceName: e.ServiceName.ValueString(),
			Alias:       e.Alias.ValueStringPointer(),
			PrivateDNS:  e.PrivateDNS.ValueBoolPointer(),
		})
	}

	var tags []*sdk.KeyValueInput
	for _, t := range e.Tags {
		tags = append(tags, &sdk.KeyValueInput{
			Key:   t.Key.ValueString(),
			Value: t.Value.ValueString(),
		})
	}

	var externalBuckets []*sdk.AWSEnvExternalBucketSpecInput
	for _, b := range e.ExternalBuckets {
		externalBuckets = append(externalBuckets, &sdk.AWSEnvExternalBucketSpecInput{
			Name:      b.Name.ValueString(),
			KmsKeyArn: b.KmsKeyArn.ValueStringPointer(),
		})
	}

	var assumableRoles []*sdk.AWSEnvAssumableRoleSpecInput
	for _, r := range e.AssumableRoles {
		assumableRoles = append(assumableRoles, &sdk.AWSEnvAssumableRoleSpecInput{RoleArn: r.RoleArn.ValueString()})
	}

	var eksAccessEntries []*sdk.AWSEnvEKSAccessEntrySpecInput
	for _, a := range e.EksAccessEntries {
		eksAccessEntries = append(eksAccessEntries, &sdk.AWSEnvEKSAccessEntrySpecInput{
			PrincipalArn: a.PrincipalArn.ValueString(),
			AccessLevel:  sdk.AWSEnvEKSAccessLevel(a.AccessLevel.ValueString()),
		})
	}

	backups := backupsToSDK(e.Backups)
	maintenanceWindows := common.MaintenanceWindowsToSDK(e.MaintenanceWindows)
	LoadBalancers := loadBalancersToSDK(e.LoadBalancers)
	nodeGroups, diags := nodeGroupsToSDK(ctx, e.NodeGroups)
	allDiags.Append(diags...)
	loadBalancingStrategy := (*sdk.LoadBalancingStrategy)(e.LoadBalancingStrategy.ValueStringPointer())
	cloudConnect := e.CloudConnect.ValueBool()

	iceberg := icebergToSDK(e.Iceberg)
	metricsEndpoint := common.MetricsEndpointToSDK(e.MetricsEndpoint)
	customDomain, customDomains, diags := common.CustomDomainsToSDK(ctx, e.CustomDomain, e.CustomDomains)
	allDiags.Append(diags...)
	datadog := common.DatadogToSDK(e.Datadog)

	create := sdk.CreateAWSEnvInput{
		Name: e.Name.ValueString(),
		Spec: &sdk.CreateAWSEnvSpecInput{
			CustomDomain:                 customDomain,
			CustomDomains:                customDomains,
			LoadBalancingStrategy:        loadBalancingStrategy,
			LoadBalancers:                LoadBalancers,
			NodeGroups:                   nodeGroups,
			Region:                       e.Region.ValueString(),
			Nat:                          e.NAT.ValueBoolPointer(),
			AWSAccountID:                 e.AWSAccountID.ValueString(),
			Cidr:                         e.CIDR.ValueString(),
			Zones:                        zones,
			PeeringConnections:           peeringConnections,
			Endpoints:                    endpoints,
			Tags:                         tags,
			CloudConnect:                 &cloudConnect,
			MaintenanceWindows:           maintenanceWindows,
			PermissionsBoundaryPolicyArn: e.PermissionsBoundaryPolicyArn.ValueStringPointer(),
			ResourcePrefix:               e.ResourcePrefix.ValueStringPointer(),
			KmsKeyArn:                    e.KmsKeyArn.ValueStringPointer(),
			ExternalBuckets:              externalBuckets,
			AssumableRoles:               assumableRoles,
			Backups:                      backups,
			Iceberg:                      iceberg,
			MetricsEndpoint:              metricsEndpoint,
			Datadog:                      datadog,
			EksLogging:                   e.EksLogging.ValueBoolPointer(),
			Mfa:                          e.MFA.ValueBoolPointer(),
			EksAccessEntries:             eksAccessEntries,
			ClickHouseClusters:           clickHouseClusters,
			ClickHouseKeepers:            clickHouseKeepers,
		},
	}

	icebergUpdate := icebergToUpdateSDK(e.Iceberg)

	strategy := sdk.UpdateStrategyReplace
	update := sdk.UpdateAWSEnvInput{
		Name:           e.Name.ValueString(),
		UpdateStrategy: &strategy,
		Spec: &sdk.AWSEnvUpdateSpecInput{
			CustomDomain:            customDomain,
			CustomDomains:           customDomains,
			LoadBalancingStrategy:   loadBalancingStrategy,
			LoadBalancers:           LoadBalancers,
			NodeGroups:              nodeGroups,
			Zones:                   zones,
			PeeringConnections:      peeringConnections,
			Endpoints:               endpoints,
			Tags:                    tags,
			MaintenanceWindows:      maintenanceWindows,
			ExternalBuckets:         externalBuckets,
			AssumableRoles:          assumableRoles,
			Backups:                 backups,
			Iceberg:                 icebergUpdate,
			MetricsEndpoint:         metricsEndpoint,
			Datadog:                 datadog,
			EksLogging:              e.EksLogging.ValueBoolPointer(),
			Mfa:                     e.MFA.ValueBoolPointer(),
			EksAccessEntries:        eksAccessEntries,
			ClickHouseClustersPatch: clickHouseClustersPatch(updateClusters, priorClusterInputs, common.ClickHouseNamesToDelete(priorClusters, e.ClickHouseClusters)),
			ClickHouseKeepersPatch:  clickHouseKeepersPatch(clickHouseKeepers, priorKeeperInputs, common.ClickHouseNamesToDelete(priorKeepers, e.ClickHouseKeepers)),
		},
	}

	return create, update, allDiags
}

func (model *AWSEnvModel) toModel(env sdk.GetAWSEnv_AWSEnv) diag.Diagnostics {
	var allDiags diag.Diagnostics
	model.Name = types.StringValue(env.Name)
	model.CIDR = types.StringValue(env.Spec.Cidr)
	model.Region = types.StringValue(env.Spec.Region)
	model.NAT = types.BoolValue(env.Spec.Nat)
	model.AWSAccountID = types.StringValue(env.Spec.AWSAccountID)
	customDomain, customDomains, diags := common.CustomDomainsToModel(model.CustomDomains, env.Spec.CustomDomain, env.Spec.CustomDomains)
	allDiags.Append(diags...)
	model.CustomDomain = customDomain
	model.CustomDomains = customDomains
	model.LoadBalancingStrategy = types.StringValue(string(env.Spec.LoadBalancingStrategy))
	model.LoadBalancers = loadBalancersToModel(env.Spec.LoadBalancers)
	nodeGroups, diags := nodeGroupsToModel(env.Spec.NodeGroups)
	allDiags.Append(diags...)
	model.NodeGroups = nodeGroups
	// Reorder list fields the API may return out of config order, to avoid drift.
	env.Spec.MaintenanceWindows = common.ReorderByKey(model.MaintenanceWindows, env.Spec.MaintenanceWindows,
		func(m common.MaintenanceWindowModel) string { return m.Name.ValueString() },
		func(s *sdk.AWSEnvSpecFragment_MaintenanceWindows) string { return s.Name },
	)
	env.Spec.Endpoints = common.ReorderByKey(model.Endpoints, env.Spec.Endpoints,
		func(m AWSEnvEndpointModel) string { return m.ServiceName.ValueString() },
		func(s *sdk.AWSEnvSpecFragment_Endpoints) string { return s.ServiceName },
	)
	env.Spec.PeeringConnections = common.ReorderByKey(model.PeeringConnections, env.Spec.PeeringConnections,
		func(m AWSEnvPeeringConnectionModel) string { return m.VpcID.ValueString() },
		func(s *sdk.AWSEnvSpecFragment_PeeringConnections) string { return s.VpcID },
	)
	env.Spec.Tags = common.ReorderByKey(model.Tags, env.Spec.Tags,
		func(m common.KeyValueModel) string { return m.Key.ValueString() },
		func(s *sdk.AWSEnvSpecFragment_Tags) string { return s.Key },
	)
	env.Spec.ExternalBuckets = common.ReorderByKey(model.ExternalBuckets, env.Spec.ExternalBuckets,
		func(m AWSEnvExternalBucketModel) string { return m.Name.ValueString() },
		func(s *sdk.AWSEnvSpecFragment_ExternalBuckets) string { return s.Name },
	)
	env.Spec.AssumableRoles = common.ReorderByKey(model.AssumableRoles, env.Spec.AssumableRoles,
		func(m common.AssumableRoleModel) string { return m.RoleArn.ValueString() },
		func(s *sdk.AWSEnvSpecFragment_AssumableRoles) string { return s.RoleArn },
	)
	model.MaintenanceWindows = common.MaintenanceWindowsToModel(env.Spec.MaintenanceWindows)
	zones, diags := common.ListToModel(env.Spec.Zones)
	allDiags.Append(diags...)
	model.Zones = zones
	model.PermissionsBoundaryPolicyArn = types.StringPointerValue(env.Spec.PermissionsBoundaryPolicyArn)
	model.ResourcePrefix = types.StringValue(env.Spec.ResourcePrefix)
	model.KmsKeyArn = types.StringPointerValue(env.Spec.KmsKeyArn)

	var peeringConnections []AWSEnvPeeringConnectionModel
	for _, p := range env.Spec.PeeringConnections {
		peeringConnections = append(peeringConnections, AWSEnvPeeringConnectionModel{
			AWSAccountID: types.StringPointerValue(p.AWSAccountID),
			VpcID:        types.StringValue(p.VpcID),
			VpcRegion:    types.StringPointerValue(p.VpcRegion),
		})
	}

	var endpoints []AWSEnvEndpointModel
	for _, e := range env.Spec.Endpoints {
		endpoints = append(endpoints, AWSEnvEndpointModel{
			ServiceName: types.StringValue(e.ServiceName),
			Alias:       types.StringPointerValue(e.Alias),
			PrivateDNS:  types.BoolValue(e.PrivateDNS),
		})
	}

	var tags []common.KeyValueModel
	for _, t := range env.Spec.Tags {
		tags = append(tags, common.KeyValueModel{
			Key:   types.StringValue(t.Key),
			Value: types.StringValue(t.Value),
		})
	}

	var externalBuckets []AWSEnvExternalBucketModel
	for _, b := range env.Spec.ExternalBuckets {
		externalBuckets = append(externalBuckets, AWSEnvExternalBucketModel{
			Name:      types.StringValue(b.Name),
			KmsKeyArn: types.StringPointerValue(b.KmsKeyArn),
		})
	}

	var assumableRoles []common.AssumableRoleModel
	for _, r := range env.Spec.AssumableRoles {
		assumableRoles = append(assumableRoles, common.AssumableRoleModel{RoleArn: types.StringValue(r.RoleArn)})
	}

	var eksAccessEntries []AWSEnvEKSAccessEntryModel
	for _, a := range env.Spec.EksAccessEntries {
		eksAccessEntries = append(eksAccessEntries, AWSEnvEKSAccessEntryModel{
			PrincipalArn: types.StringValue(a.PrincipalArn),
			AccessLevel:  types.StringValue(string(a.AccessLevel)),
		})
	}

	reorderIceberg(model.Iceberg, env.Spec.Iceberg)

	backups := backupsToModel(env.Spec.Backups)
	iceberg := icebergToModel(env.Spec.Iceberg)

	model.Tags = tags
	model.Endpoints = endpoints
	model.ExternalBuckets = externalBuckets
	model.AssumableRoles = assumableRoles
	model.Backups = backups
	model.Iceberg = iceberg
	model.PeeringConnections = peeringConnections
	model.SpecRevision = types.Int64Value(env.SpecRevision)
	model.MFA = types.BoolValue(env.Spec.Mfa)
	clickHouseClusters, diags := clickHouseClustersToModel(model.ClickHouseClusters, env.Spec.ClickHouseClusters)
	allDiags.Append(diags...)
	model.ClickHouseClusters = clickHouseClusters
	model.ClickHouseKeepers = clickHouseKeepersToModel(model.ClickHouseKeepers, env.Spec.ClickHouseKeepers)
	model.CloudConnect = types.BoolValue(env.Spec.CloudConnect)
	model.EksLogging = types.BoolValue(env.Spec.EksLogging)
	model.EksAccessEntries = eksAccessEntries
	model.MetricsEndpoint = common.MetricsEndpointToModel(model.MetricsEndpoint, env.Spec.MetricsEndpoint.Enabled, env.Spec.MetricsEndpoint.SourceIPRanges)
	model.Datadog = common.DatadogToModel(model.Datadog, env.Spec.Datadog.Enabled, env.Spec.Datadog.Domain, env.Spec.Datadog.LogsEnabled, env.Spec.Datadog.MetricsEnabled)

	return allDiags
}

func loadBalancersToSDK(loadBalancers *LoadBalancersModel) *sdk.AWSEnvLoadBalancersSpecInput {
	if loadBalancers == nil {
		return nil
	}

	var public *sdk.AWSEnvLoadBalancerPublicSpecInput
	var internal *sdk.AWSEnvLoadBalancerInternalSpecInput

	if loadBalancers.Public != nil {
		public = &sdk.AWSEnvLoadBalancerPublicSpecInput{
			Enabled:        loadBalancers.Public.Enabled.ValueBoolPointer(),
			SourceIPRanges: common.ListStringToSDK(loadBalancers.Public.SourceIPRanges),
			CrossZone:      loadBalancers.Public.CrossZone.ValueBoolPointer(),
		}
	}

	if loadBalancers.Internal != nil {
		var endpointServiceAllowedPrincipals []string
		for _, ap := range loadBalancers.Internal.EndpointServiceAllowedPrincipals {
			endpointServiceAllowedPrincipals = append(endpointServiceAllowedPrincipals, ap.ValueString())
		}

		var endpointServiceSupportedRegions []string
		for _, sr := range loadBalancers.Internal.EndpointServiceSupportedRegions {
			endpointServiceSupportedRegions = append(endpointServiceSupportedRegions, sr.ValueString())
		}

		internal = &sdk.AWSEnvLoadBalancerInternalSpecInput{
			Enabled:                          loadBalancers.Internal.Enabled.ValueBoolPointer(),
			SourceIPRanges:                   common.ListStringToSDK(loadBalancers.Internal.SourceIPRanges),
			CrossZone:                        loadBalancers.Internal.CrossZone.ValueBoolPointer(),
			EndpointServiceAllowedPrincipals: endpointServiceAllowedPrincipals,
			EndpointServiceSupportedRegions:  endpointServiceSupportedRegions,
		}
	}

	return &sdk.AWSEnvLoadBalancersSpecInput{
		Public:   public,
		Internal: internal,
	}
}

func loadBalancersToModel(loadBalancers sdk.AWSEnvSpecFragment_LoadBalancers) *LoadBalancersModel {
	model := &LoadBalancersModel{}

	var publicSourceIpRanges []types.String
	for _, s := range loadBalancers.Public.SourceIPRanges {
		publicSourceIpRanges = append(publicSourceIpRanges, types.StringValue(s))
	}

	model.Public = &PublicLoadBalancerModel{
		Enabled:        types.BoolValue(loadBalancers.Public.Enabled),
		SourceIPRanges: publicSourceIpRanges,
		CrossZone:      types.BoolValue(loadBalancers.Public.CrossZone),
	}

	var internalSourceIpRanges []types.String
	for _, s := range loadBalancers.Internal.SourceIPRanges {
		internalSourceIpRanges = append(internalSourceIpRanges, types.StringValue(s))
	}

	var endpointServiceAllowedPrincipals []types.String
	for _, e := range loadBalancers.Internal.EndpointServiceAllowedPrincipals {
		endpointServiceAllowedPrincipals = append(endpointServiceAllowedPrincipals, types.StringValue(e))
	}

	var endpointServiceSupportedRegions []types.String
	for _, e := range loadBalancers.Internal.EndpointServiceSupportedRegions {
		endpointServiceSupportedRegions = append(endpointServiceSupportedRegions, types.StringValue(e))
	}

	model.Internal = &InternalLoadBalancerModel{
		Enabled:                          types.BoolValue(loadBalancers.Internal.Enabled),
		SourceIPRanges:                   internalSourceIpRanges,
		CrossZone:                        types.BoolValue(loadBalancers.Internal.CrossZone),
		EndpointServiceAllowedPrincipals: endpointServiceAllowedPrincipals,
		EndpointServiceSupportedRegions:  endpointServiceSupportedRegions,
	}

	return model
}

func nodeGroupsToSDK(ctx context.Context, nodeGroups []common.NodeGroupsModel) ([]*sdk.AWSEnvNodeGroupSpecInput, diag.Diagnostics) {
	var allDiags diag.Diagnostics
	var sdkNodeGroups []*sdk.AWSEnvNodeGroupSpecInput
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

		sdkNodeGroups = append(sdkNodeGroups, &sdk.AWSEnvNodeGroupSpecInput{
			Name:            np.Name.ValueStringPointer(),
			NodeType:        np.NodeType.ValueString(),
			Zones:           zones,
			Reservations:    reservations,
			CapacityPerZone: np.CapacityPerZone.ValueInt64(),
		})
	}

	return sdkNodeGroups, allDiags
}

func reorderNodeGroupZones(ctx context.Context, model []common.NodeGroupsModel, items []*sdk.AWSEnvSpecFragment_NodeGroups) diag.Diagnostics {
	return common.ReorderNodeGroupZones(ctx, model, items,
		func(m common.NodeGroupsModel) string { return m.NodeType.ValueString() },
		func(s *sdk.AWSEnvSpecFragment_NodeGroups) string { return s.NodeType },
		func(m common.NodeGroupsModel) types.List { return m.Zones },
		func(s *sdk.AWSEnvSpecFragment_NodeGroups) *[]string { return &s.Zones },
	)
}

func nodeGroupsToModel(nodeGroups []*sdk.AWSEnvSpecFragment_NodeGroups) ([]common.NodeGroupsModel, diag.Diagnostics) {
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

func backupsToSDK(backups *AWSEnvBackupsModel) *sdk.AWSEnvBackupsSpecInput {
	if backups == nil || backups.CustomBucket == nil {
		return nil
	}

	return &sdk.AWSEnvBackupsSpecInput{
		CustomBucket: &sdk.AWSEnvBackupsCustomBucketSpecInput{
			Name:    backups.CustomBucket.Name.ValueString(),
			Region:  backups.CustomBucket.Region.ValueString(),
			RoleArn: backups.CustomBucket.RoleArn.ValueString(),
		},
	}
}

func backupsToModel(backups *sdk.AWSEnvSpecFragment_Backups) *AWSEnvBackupsModel {
	if backups == nil || backups.CustomBucket == nil {
		return nil
	}

	return &AWSEnvBackupsModel{
		CustomBucket: &AWSEnvCustomBucketModel{
			Name:    types.StringValue(backups.CustomBucket.Name),
			Region:  types.StringValue(backups.CustomBucket.Region),
			RoleArn: types.StringValue(backups.CustomBucket.RoleArn),
		},
	}
}

func icebergToSDK(iceberg *AWSEnvIcebergModel) *sdk.IcebergInputSpec {
	if iceberg == nil {
		return nil
	}

	var catalogs []*sdk.IcebergCatalogInputSpec
	for _, c := range iceberg.Catalogs {
		catalog := &sdk.IcebergCatalogInputSpec{
			Name:                   c.Name.ValueStringPointer(),
			Type:                   sdk.IcebergCatalogTypeSpec(c.Type.ValueString()),
			AnonymousAccessEnabled: c.AnonymousAccessEnabled.ValueBoolPointer(),
		}

		if c.Maintenance != nil {
			catalog.Maintenance = &sdk.IcebergCatalogMaintenanceInputSpec{
				Enabled: c.Maintenance.Enabled.ValueBool(),
			}
		}

		var watches []*sdk.IcebergCatalogWatchInputSpec
		for _, w := range c.Watches {
			var paths []string
			for _, p := range w.PathsRelativeToTableLocation {
				paths = append(paths, p.ValueString())
			}
			watches = append(watches, &sdk.IcebergCatalogWatchInputSpec{
				Table:                        w.Table.ValueString(),
				PathsRelativeToTableLocation: paths,
			})
		}
		catalog.Watches = watches

		catalogs = append(catalogs, catalog)
	}

	return &sdk.IcebergInputSpec{
		Catalogs: catalogs,
	}
}

func icebergToUpdateSDK(iceberg *AWSEnvIcebergModel) *sdk.IcebergUpdateInputSpec {
	if iceberg == nil {
		return nil
	}

	var catalogs []*sdk.IcebergCatalogInputSpec
	for _, c := range iceberg.Catalogs {
		catalog := &sdk.IcebergCatalogInputSpec{
			Name:                   c.Name.ValueStringPointer(),
			Type:                   sdk.IcebergCatalogTypeSpec(c.Type.ValueString()),
			AnonymousAccessEnabled: c.AnonymousAccessEnabled.ValueBoolPointer(),
		}

		if c.Maintenance != nil {
			catalog.Maintenance = &sdk.IcebergCatalogMaintenanceInputSpec{
				Enabled: c.Maintenance.Enabled.ValueBool(),
			}
		}

		var watches []*sdk.IcebergCatalogWatchInputSpec
		for _, w := range c.Watches {
			var paths []string
			for _, p := range w.PathsRelativeToTableLocation {
				paths = append(paths, p.ValueString())
			}
			watches = append(watches, &sdk.IcebergCatalogWatchInputSpec{
				Table:                        w.Table.ValueString(),
				PathsRelativeToTableLocation: paths,
			})
		}
		catalog.Watches = watches

		catalogs = append(catalogs, catalog)
	}

	return &sdk.IcebergUpdateInputSpec{
		Catalogs: catalogs,
	}
}

func ptrString(s *string) string {
	if s != nil {
		return *s
	}
	return ""
}

// name is optional, so unnamed catalogs would collide on it alone; type disambiguates, positional pairing covers the rest.
func icebergCatalogKey(name, catalogType string) string {
	return name + "\x1f" + catalogType
}

// Config order for catalogs and their watches, or the API echo drifts; mutates spec in place.
func reorderIceberg(model *AWSEnvIcebergModel, spec *sdk.AWSEnvSpecFragment_Iceberg) {
	if model == nil || spec == nil {
		return
	}

	spec.Catalogs = common.ReorderByKey(model.Catalogs, spec.Catalogs,
		func(m AWSEnvIcebergCatalogModel) string {
			return icebergCatalogKey(m.Name.ValueString(), m.Type.ValueString())
		},
		func(s *sdk.AWSEnvSpecFragment_Iceberg_Catalogs) string {
			return icebergCatalogKey(ptrString(s.Name), string(s.Type))
		},
	)

	for _, mc := range model.Catalogs {
		for _, sc := range spec.Catalogs {
			if icebergCatalogKey(mc.Name.ValueString(), mc.Type.ValueString()) != icebergCatalogKey(ptrString(sc.Name), string(sc.Type)) {
				continue
			}
			sc.Watches = common.ReorderByKey(mc.Watches, sc.Watches,
				func(m AWSEnvIcebergCatalogWatchModel) string { return m.Table.ValueString() },
				func(s *sdk.AWSEnvSpecFragment_Iceberg_Catalogs_Watches) string { return s.Table },
			)
			break
		}
	}
}

func icebergToModel(iceberg *sdk.AWSEnvSpecFragment_Iceberg) *AWSEnvIcebergModel {
	if iceberg == nil || len(iceberg.Catalogs) == 0 {
		return nil
	}

	var catalogs []AWSEnvIcebergCatalogModel
	for _, c := range iceberg.Catalogs {
		catalog := AWSEnvIcebergCatalogModel{
			Name:                   types.StringPointerValue(c.Name),
			Type:                   types.StringValue(string(c.Type)),
			AnonymousAccessEnabled: types.BoolPointerValue(c.AnonymousAccessEnabled),
		}

		catalog.Maintenance = &AWSEnvIcebergCatalogMaintenanceModel{
			Enabled: types.BoolValue(c.Maintenance.Enabled),
		}

		var watches []AWSEnvIcebergCatalogWatchModel
		for _, w := range c.Watches {
			var paths []types.String
			for _, p := range w.PathsRelativeToTableLocation {
				paths = append(paths, types.StringValue(p))
			}
			watches = append(watches, AWSEnvIcebergCatalogWatchModel{
				Table:                        types.StringValue(w.Table),
				PathsRelativeToTableLocation: paths,
			})
		}
		catalog.Watches = watches

		catalogs = append(catalogs, catalog)
	}

	return &AWSEnvIcebergModel{
		Catalogs: catalogs,
	}
}
