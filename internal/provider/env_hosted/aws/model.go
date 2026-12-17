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

type AWSEnvHostedModel struct {
	Id                 types.String                                  `tfsdk:"id"`
	Name               types.String                                  `tfsdk:"name"`
	Region             types.String                                  `tfsdk:"region"`
	CIDR               types.String                                  `tfsdk:"cidr"`
	ZoneIDs            types.List                                    `tfsdk:"zone_ids"`
	ResourcePrefix     types.String                                  `tfsdk:"resource_prefix"`
	KmsKeyArn          types.String                                  `tfsdk:"kms_key_arn"`
	CustomDomains      types.List                                    `tfsdk:"custom_domains"`
	LoadBalancers      *LoadBalancersModel                           `tfsdk:"load_balancers"`
	NodeGroups         []hosted.NodeGroupsModel                      `tfsdk:"node_groups"`
	MaintenanceWindows []common.MaintenanceWindowModel               `tfsdk:"maintenance_windows"`
	Endpoints          []EndpointModel                               `tfsdk:"endpoints"`
	ExternalBuckets    []ExternalBucketModel                         `tfsdk:"external_buckets"`
	AssumableRoles     []common.AssumableRoleModel                   `tfsdk:"assumable_roles"`
	Backups            *BackupsModel                                 `tfsdk:"backups"`
	Iceberg            *IcebergModel                                 `tfsdk:"iceberg"`
	MetricsEndpoint    *common.MetricsEndpointModel                  `tfsdk:"metrics_endpoint"`
	Datadog            *common.DatadogModel                          `tfsdk:"datadog"`
	MFA                types.Bool                                    `tfsdk:"mfa"`
	ClickHouseClusters map[string]AWSEnvHostedClickHouseClusterModel `tfsdk:"clickhouse_clusters"`
	ClickHouseKeepers  map[string]AWSEnvHostedClickHouseKeeperModel  `tfsdk:"clickhouse_keepers"`

	SpecRevision types.Int64 `tfsdk:"spec_revision"`
}

// Split models: `timeouts`, the delete flags and `allow_clickhouse_data_loss` only exist on the resource schema and the framework requires an exact struct/schema match.
type AWSEnvHostedResourceModel struct {
	AWSEnvHostedModel
	ForceDestroy                 types.Bool     `tfsdk:"force_destroy"`
	ForceDestroyClusters         types.Bool     `tfsdk:"force_destroy_clusters"`
	SkipDeprovisionOnDestroy     types.Bool     `tfsdk:"skip_deprovision_on_destroy"`
	AllowDeleteWhileDisconnected types.Bool     `tfsdk:"allow_delete_while_disconnected"`
	AllowClickHouseDataLoss      types.Bool     `tfsdk:"allow_clickhouse_data_loss"`
	Timeouts                     timeouts.Value `tfsdk:"timeouts"`
}

func (m *AWSEnvHostedResourceModel) clickHouse() common.ClickHouseAttributes[AWSEnvHostedClickHouseClusterModel, AWSEnvHostedClickHouseKeeperModel] {
	return common.ClickHouseAttributes[AWSEnvHostedClickHouseClusterModel, AWSEnvHostedClickHouseKeeperModel]{
		AllowDataLoss: &m.AllowClickHouseDataLoss,
		SpecRevision:  &m.SpecRevision,
		Clusters:      &m.ClickHouseClusters,
		Keepers:       &m.ClickHouseKeepers,
	}
}

type AWSEnvHostedDataSourceModel struct {
	AWSEnvHostedModel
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
	Enabled                          types.Bool     `tfsdk:"enabled"`
	SourceIPRanges                   []types.String `tfsdk:"source_ip_ranges"`
	EndpointServiceAllowedPrincipals []types.String `tfsdk:"endpoint_service_allowed_principals"`
	EndpointServiceSupportedRegions  []types.String `tfsdk:"endpoint_service_supported_regions"`
}

type EndpointModel struct {
	ServiceName types.String `tfsdk:"service_name"`
	Alias       types.String `tfsdk:"alias"`
}

type ExternalBucketModel struct {
	Name      types.String `tfsdk:"name"`
	KmsKeyArn types.String `tfsdk:"kms_key_arn"`
}

type BackupsModel struct {
	CustomBucket *CustomBucketModel `tfsdk:"custom_bucket"`
}

type CustomBucketModel struct {
	Name    types.String `tfsdk:"name"`
	Region  types.String `tfsdk:"region"`
	RoleArn types.String `tfsdk:"role_arn"`
}

type IcebergModel struct {
	Catalogs []IcebergCatalogModel `tfsdk:"catalogs"`
}

type IcebergCatalogModel struct {
	Name                   types.String                    `tfsdk:"name"`
	Type                   types.String                    `tfsdk:"type"`
	CustomS3Bucket         types.String                    `tfsdk:"custom_s3_bucket"`
	CustomS3BucketPath     types.String                    `tfsdk:"custom_s3_bucket_path"`
	CustomS3TableBucketArn types.String                    `tfsdk:"custom_s3_table_bucket_arn"`
	Region                 types.String                    `tfsdk:"region"`
	AnonymousAccessEnabled types.Bool                      `tfsdk:"anonymous_access_enabled"`
	Maintenance            *IcebergCatalogMaintenanceModel `tfsdk:"maintenance"`
	Watches                []IcebergCatalogWatchModel      `tfsdk:"watches"`
}

type IcebergCatalogMaintenanceModel struct {
	Enabled types.Bool `tfsdk:"enabled"`
}

type IcebergCatalogWatchModel struct {
	Table                        types.String   `tfsdk:"table"`
	PathsRelativeToTableLocation []types.String `tfsdk:"paths_relative_to_table_location"`
}

// prior is the update's starting state; it decides which ClickHouse entries are deleted and which are not resent.
// Unconfirmed entries may not exist despite being in prior, so they are resent whole.
func (e AWSEnvHostedModel) toSDK(ctx context.Context, prior *AWSEnvHostedModel, unconfirmed common.ClickHouseNames) (sdk.CreateAWSEnvHostedInput, sdk.UpdateAWSEnvHostedInput, diag.Diagnostics) {
	var allDiags diag.Diagnostics

	clickHouseClusters, diags := clickHouseClustersToSDK(ctx, e.ClickHouseClusters)
	allDiags.Append(diags...)
	clickHouseKeepers, diags := clickHouseKeepersToSDK(ctx, e.ClickHouseKeepers)
	allDiags.Append(diags...)
	var priorClusters map[string]AWSEnvHostedClickHouseClusterModel
	var priorKeepers map[string]AWSEnvHostedClickHouseKeeperModel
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

	zoneIDs, diags := hosted.OptionalListToSDK(ctx, e.ZoneIDs)
	allDiags.Append(diags...)
	customDomains, diags := hosted.OptionalListToSDK(ctx, e.CustomDomains)
	allDiags.Append(diags...)

	var endpoints []*sdk.AWSEnvHostedEndpointSpecInput
	for _, endpoint := range e.Endpoints {
		endpoints = append(endpoints, &sdk.AWSEnvHostedEndpointSpecInput{
			ServiceName: endpoint.ServiceName.ValueString(),
			Alias:       endpoint.Alias.ValueStringPointer(),
		})
	}

	var externalBuckets []*sdk.AWSEnvHostedExternalBucketSpecInput
	for _, bucket := range e.ExternalBuckets {
		externalBuckets = append(externalBuckets, &sdk.AWSEnvHostedExternalBucketSpecInput{
			Name:      bucket.Name.ValueString(),
			KmsKeyArn: bucket.KmsKeyArn.ValueStringPointer(),
		})
	}

	var assumableRoles []*sdk.AWSEnvHostedAssumableRoleSpecInput
	for _, r := range e.AssumableRoles {
		assumableRoles = append(assumableRoles, &sdk.AWSEnvHostedAssumableRoleSpecInput{RoleArn: r.RoleArn.ValueString()})
	}

	nodeGroups, diags := nodeGroupsToSDK(ctx, e.NodeGroups)
	allDiags.Append(diags...)

	loadBalancers := loadBalancersToSDK(e.LoadBalancers)
	maintenanceWindows := common.MaintenanceWindowsToSDK(e.MaintenanceWindows)
	backups := backupsToSDK(e.Backups)
	metricsEndpoint := common.MetricsEndpointToSDK(e.MetricsEndpoint)
	datadog := common.DatadogToSDK(e.Datadog)
	catalogs := icebergCatalogsToSDK(e.Iceberg)

	var iceberg *sdk.AWSEnvHostedIcebergInputSpec
	var icebergUpdate *sdk.AWSEnvHostedIcebergUpdateInputSpec
	if e.Iceberg != nil {
		iceberg = &sdk.AWSEnvHostedIcebergInputSpec{Catalogs: catalogs}
		icebergUpdate = &sdk.AWSEnvHostedIcebergUpdateInputSpec{Catalogs: catalogs}
	}

	create := sdk.CreateAWSEnvHostedInput{
		Name: e.Name.ValueString(),
		Spec: &sdk.CreateAWSEnvHostedSpecInput{
			Region:             e.Region.ValueString(),
			ZoneIDs:            zoneIDs,
			ResourcePrefix:     e.ResourcePrefix.ValueStringPointer(),
			KmsKeyArn:          e.KmsKeyArn.ValueStringPointer(),
			CustomDomains:      customDomains,
			LoadBalancers:      loadBalancers,
			NodeGroups:         nodeGroups,
			MaintenanceWindows: maintenanceWindows,
			Endpoints:          endpoints,
			ExternalBuckets:    externalBuckets,
			AssumableRoles:     assumableRoles,
			Backups:            backups,
			Iceberg:            iceberg,
			MetricsEndpoint:    metricsEndpoint,
			Datadog:            datadog,
			Mfa:                e.MFA.ValueBoolPointer(),
			ClickHouseClusters: clickHouseClusters,
			ClickHouseKeepers:  clickHouseKeepers,
		},
	}

	strategy := sdk.UpdateStrategyReplace
	update := sdk.UpdateAWSEnvHostedInput{
		Name:           e.Name.ValueString(),
		UpdateStrategy: &strategy,
		Spec: &sdk.AWSEnvHostedUpdateSpecInput{
			ZoneIDs:                 zoneIDs,
			CustomDomains:           customDomains,
			LoadBalancers:           loadBalancers,
			NodeGroups:              nodeGroups,
			MaintenanceWindows:      maintenanceWindows,
			Endpoints:               endpoints,
			ExternalBuckets:         externalBuckets,
			AssumableRoles:          assumableRoles,
			Backups:                 backups,
			Iceberg:                 icebergUpdate,
			MetricsEndpoint:         metricsEndpoint,
			Datadog:                 datadog,
			Mfa:                     e.MFA.ValueBoolPointer(),
			ClickHouseClustersPatch: clickHouseClustersPatch(updateClusters, priorClusterInputs, common.ClickHouseNamesToDelete(priorClusters, e.ClickHouseClusters)),
			ClickHouseKeepersPatch:  clickHouseKeepersPatch(clickHouseKeepers, priorKeeperInputs, common.ClickHouseNamesToDelete(priorKeepers, e.ClickHouseKeepers)),
		},
	}

	return create, update, allDiags
}

// applySpec maps the spec every create/read/update returns, after reordering the
// lists the API may hand back in a different order than the user configured them.
func (model *AWSEnvHostedModel) applySpec(ctx context.Context, name string, spec *sdk.AWSEnvHostedSpecFragment, specRevision int64) diag.Diagnostics {
	var allDiags diag.Diagnostics
	if spec == nil {
		allDiags.AddError("Empty environment spec", "The API returned an environment without a spec.")
		return allDiags
	}

	nodeGroupSpecKey := func(s *sdk.AWSEnvHostedSpecFragment_NodeGroups) string { return s.Name }
	spec.NodeGroups = common.ReorderByKey(model.NodeGroups, spec.NodeGroups, hosted.NodeGroupKey, nodeGroupSpecKey)
	allDiags.Append(common.ReorderNodeGroupZones(ctx, model.NodeGroups, spec.NodeGroups,
		hosted.NodeGroupKey,
		nodeGroupSpecKey,
		func(m hosted.NodeGroupsModel) types.List { return m.ZoneIDs },
		func(s *sdk.AWSEnvHostedSpecFragment_NodeGroups) *[]string { return &s.ZoneIDs },
	)...)
	spec.MaintenanceWindows = common.ReorderByKey(model.MaintenanceWindows, spec.MaintenanceWindows,
		func(m common.MaintenanceWindowModel) string { return m.Name.ValueString() },
		func(s *sdk.AWSEnvHostedSpecFragment_MaintenanceWindows) string { return s.Name },
	)
	spec.Endpoints = common.ReorderByKey(model.Endpoints, spec.Endpoints,
		func(m EndpointModel) string { return m.ServiceName.ValueString() },
		func(s *sdk.AWSEnvHostedSpecFragment_Endpoints) string { return s.ServiceName },
	)
	spec.ExternalBuckets = common.ReorderByKey(model.ExternalBuckets, spec.ExternalBuckets,
		func(m ExternalBucketModel) string { return m.Name.ValueString() },
		func(s *sdk.AWSEnvHostedSpecFragment_ExternalBuckets) string { return s.Name },
	)
	spec.AssumableRoles = common.ReorderByKey(model.AssumableRoles, spec.AssumableRoles,
		func(m common.AssumableRoleModel) string { return m.RoleArn.ValueString() },
		func(s *sdk.AWSEnvHostedSpecFragment_AssumableRoles) string { return s.RoleArn },
	)
	reorderIceberg(model.Iceberg, spec.Iceberg)

	zoneIDs, diags := common.ReorderList(ctx, model.ZoneIDs, spec.ZoneIDs)
	allDiags.Append(diags...)

	model.Name = types.StringValue(name)
	model.SpecRevision = types.Int64Value(specRevision)
	model.MFA = types.BoolValue(spec.Mfa)
	model.Region = types.StringValue(spec.Region)
	model.CIDR = types.StringValue(spec.Cidr)
	model.ResourcePrefix = types.StringValue(spec.ResourcePrefix)
	model.KmsKeyArn = types.StringPointerValue(spec.KmsKeyArn)

	model.ZoneIDs, diags = common.ListToModel(zoneIDs)
	allDiags.Append(diags...)
	model.CustomDomains, diags = hosted.OptionalListToModel(model.CustomDomains, spec.CustomDomains)
	allDiags.Append(diags...)
	model.NodeGroups, diags = nodeGroupsToModel(spec.NodeGroups)
	allDiags.Append(diags...)

	model.LoadBalancers = loadBalancersToModel(spec.LoadBalancers)
	model.MaintenanceWindows = common.MaintenanceWindowsToModel(spec.MaintenanceWindows)
	model.Endpoints = endpointsToModel(spec.Endpoints)
	model.ExternalBuckets = externalBucketsToModel(spec.ExternalBuckets)
	model.AssumableRoles = assumableRolesToModel(spec.AssumableRoles)
	model.Backups = backupsToModel(spec.Backups)
	model.Iceberg = icebergToModel(spec.Iceberg)
	model.MetricsEndpoint = common.MetricsEndpointToModel(model.MetricsEndpoint, spec.MetricsEndpoint.Enabled, spec.MetricsEndpoint.SourceIPRanges)
	model.Datadog = common.DatadogToModel(model.Datadog, spec.Datadog.Enabled, spec.Datadog.Domain, spec.Datadog.LogsEnabled, spec.Datadog.MetricsEnabled)
	model.ClickHouseClusters, diags = clickHouseClustersToModel(model.ClickHouseClusters, spec.ClickHouseClusters)
	allDiags.Append(diags...)
	model.ClickHouseKeepers = clickHouseKeepersToModel(model.ClickHouseKeepers, spec.ClickHouseKeepers)

	return allDiags
}

func loadBalancersToSDK(loadBalancers *LoadBalancersModel) *sdk.AWSEnvHostedLoadBalancersSpecInput {
	if loadBalancers == nil {
		return nil
	}

	var public *sdk.AWSEnvHostedLoadBalancerPublicSpecInput
	if loadBalancers.Public != nil {
		public = &sdk.AWSEnvHostedLoadBalancerPublicSpecInput{
			Enabled:        loadBalancers.Public.Enabled.ValueBoolPointer(),
			SourceIPRanges: common.ListStringToSDK(loadBalancers.Public.SourceIPRanges),
		}
	}

	var internal *sdk.AWSEnvHostedLoadBalancerInternalSpecInput
	if loadBalancers.Internal != nil {
		internal = &sdk.AWSEnvHostedLoadBalancerInternalSpecInput{
			Enabled:                          loadBalancers.Internal.Enabled.ValueBoolPointer(),
			SourceIPRanges:                   common.ListStringToSDK(loadBalancers.Internal.SourceIPRanges),
			EndpointServiceAllowedPrincipals: common.ListStringToSDK(loadBalancers.Internal.EndpointServiceAllowedPrincipals),
			EndpointServiceSupportedRegions:  common.ListStringToSDK(loadBalancers.Internal.EndpointServiceSupportedRegions),
		}
	}

	return &sdk.AWSEnvHostedLoadBalancersSpecInput{
		Public:   public,
		Internal: internal,
	}
}

func loadBalancersToModel(loadBalancers sdk.AWSEnvHostedSpecFragment_LoadBalancers) *LoadBalancersModel {
	return &LoadBalancersModel{
		Public: &PublicLoadBalancerModel{
			Enabled:        types.BoolValue(loadBalancers.Public.Enabled),
			SourceIPRanges: common.ListStringToModel(loadBalancers.Public.SourceIPRanges),
		},
		Internal: &InternalLoadBalancerModel{
			Enabled:                          types.BoolValue(loadBalancers.Internal.Enabled),
			SourceIPRanges:                   common.ListStringToModel(loadBalancers.Internal.SourceIPRanges),
			EndpointServiceAllowedPrincipals: common.ListStringToModel(loadBalancers.Internal.EndpointServiceAllowedPrincipals),
			EndpointServiceSupportedRegions:  common.ListStringToModel(loadBalancers.Internal.EndpointServiceSupportedRegions),
		},
	}
}

func nodeGroupsToSDK(ctx context.Context, nodeGroups []hosted.NodeGroupsModel) ([]*sdk.AWSEnvHostedNodeGroupSpecInput, diag.Diagnostics) {
	var allDiags diag.Diagnostics
	var sdkNodeGroups []*sdk.AWSEnvHostedNodeGroupSpecInput
	for _, ng := range nodeGroups {
		var reservations []sdk.NodeReservation
		if !ng.Reservations.IsUnknown() && !ng.Reservations.IsNull() {
			allDiags.Append(ng.Reservations.ElementsAs(ctx, &reservations, false)...)
		}

		zoneIDs, diags := hosted.OptionalListToSDK(ctx, ng.ZoneIDs)
		allDiags.Append(diags...)

		sdkNodeGroups = append(sdkNodeGroups, &sdk.AWSEnvHostedNodeGroupSpecInput{
			Name:            ng.Name.ValueStringPointer(),
			NodeType:        ng.NodeType.ValueString(),
			ZoneIDs:         zoneIDs,
			Reservations:    reservations,
			CapacityPerZone: ng.CapacityPerZone.ValueInt64(),
		})
	}

	return sdkNodeGroups, allDiags
}

func nodeGroupsToModel(nodeGroups []*sdk.AWSEnvHostedSpecFragment_NodeGroups) ([]hosted.NodeGroupsModel, diag.Diagnostics) {
	var allDiags diag.Diagnostics
	var models []hosted.NodeGroupsModel
	for _, ng := range nodeGroups {
		zoneIDs, diags := common.ListToModel(ng.ZoneIDs)
		allDiags.Append(diags...)
		reservations, diags := common.ReservationsToModel(ng.Reservations)
		allDiags.Append(diags...)

		models = append(models, hosted.NodeGroupsModel{
			Name:            types.StringValue(ng.Name),
			NodeType:        types.StringValue(ng.NodeType),
			ZoneIDs:         zoneIDs,
			Reservations:    reservations,
			CapacityPerZone: types.Int64Value(ng.CapacityPerZone),
		})
	}

	return models, allDiags
}

func endpointsToModel(input []*sdk.AWSEnvHostedSpecFragment_Endpoints) []EndpointModel {
	var endpoints []EndpointModel
	for _, e := range input {
		endpoints = append(endpoints, EndpointModel{
			ServiceName: types.StringValue(e.ServiceName),
			Alias:       types.StringPointerValue(e.Alias),
		})
	}

	return endpoints
}

func externalBucketsToModel(input []*sdk.AWSEnvHostedSpecFragment_ExternalBuckets) []ExternalBucketModel {
	var buckets []ExternalBucketModel
	for _, b := range input {
		buckets = append(buckets, ExternalBucketModel{
			Name:      types.StringValue(b.Name),
			KmsKeyArn: types.StringPointerValue(b.KmsKeyArn),
		})
	}

	return buckets
}

func backupsToSDK(backups *BackupsModel) *sdk.AWSEnvHostedBackupsSpecInput {
	if backups == nil || backups.CustomBucket == nil {
		return nil
	}

	return &sdk.AWSEnvHostedBackupsSpecInput{
		CustomBucket: &sdk.AWSEnvHostedBackupsCustomBucketSpecInput{
			Name:    backups.CustomBucket.Name.ValueString(),
			Region:  backups.CustomBucket.Region.ValueString(),
			RoleArn: backups.CustomBucket.RoleArn.ValueString(),
		},
	}
}

func backupsToModel(backups *sdk.AWSEnvHostedSpecFragment_Backups) *BackupsModel {
	if backups == nil || backups.CustomBucket == nil {
		return nil
	}

	return &BackupsModel{
		CustomBucket: &CustomBucketModel{
			Name:    types.StringValue(backups.CustomBucket.Name),
			Region:  types.StringValue(backups.CustomBucket.Region),
			RoleArn: types.StringValue(backups.CustomBucket.RoleArn),
		},
	}
}

func icebergCatalogsToSDK(iceberg *IcebergModel) []*sdk.AWSEnvHostedIcebergCatalogInputSpec {
	if iceberg == nil {
		return nil
	}

	var catalogs []*sdk.AWSEnvHostedIcebergCatalogInputSpec
	for _, c := range iceberg.Catalogs {
		catalog := &sdk.AWSEnvHostedIcebergCatalogInputSpec{
			Name:                   c.Name.ValueStringPointer(),
			Type:                   sdk.AWSEnvHostedIcebergCatalogTypeSpec(c.Type.ValueString()),
			CustomS3Bucket:         c.CustomS3Bucket.ValueStringPointer(),
			CustomS3BucketPath:     c.CustomS3BucketPath.ValueStringPointer(),
			CustomS3TableBucketArn: c.CustomS3TableBucketArn.ValueStringPointer(),
			Region:                 c.Region.ValueStringPointer(),
			AnonymousAccessEnabled: c.AnonymousAccessEnabled.ValueBoolPointer(),
		}

		if c.Maintenance != nil {
			catalog.Maintenance = &sdk.AWSEnvHostedIcebergCatalogMaintenanceInputSpec{
				Enabled: c.Maintenance.Enabled.ValueBool(),
			}
		}

		var watches []*sdk.AWSEnvHostedIcebergCatalogWatchInputSpec
		for _, w := range c.Watches {
			watches = append(watches, &sdk.AWSEnvHostedIcebergCatalogWatchInputSpec{
				Table:                        w.Table.ValueString(),
				PathsRelativeToTableLocation: common.ListStringToSDK(w.PathsRelativeToTableLocation),
			})
		}
		catalog.Watches = watches

		catalogs = append(catalogs, catalog)
	}

	return catalogs
}

func icebergToModel(iceberg *sdk.AWSEnvHostedSpecFragment_Iceberg) *IcebergModel {
	if iceberg == nil || len(iceberg.Catalogs) == 0 {
		return nil
	}

	var catalogs []IcebergCatalogModel
	for _, c := range iceberg.Catalogs {
		catalog := IcebergCatalogModel{
			Name:                   types.StringPointerValue(c.Name),
			Type:                   types.StringValue(string(c.Type)),
			CustomS3Bucket:         types.StringPointerValue(c.CustomS3Bucket),
			CustomS3BucketPath:     types.StringPointerValue(c.CustomS3BucketPath),
			CustomS3TableBucketArn: types.StringPointerValue(c.CustomS3TableBucketArn),
			Region:                 types.StringPointerValue(c.Region),
			AnonymousAccessEnabled: types.BoolPointerValue(c.AnonymousAccessEnabled),
			Maintenance: &IcebergCatalogMaintenanceModel{
				Enabled: types.BoolValue(c.Maintenance.Enabled),
			},
		}

		var watches []IcebergCatalogWatchModel
		for _, w := range c.Watches {
			watches = append(watches, IcebergCatalogWatchModel{
				Table:                        types.StringValue(w.Table),
				PathsRelativeToTableLocation: common.ListStringToModel(w.PathsRelativeToTableLocation),
			})
		}
		catalog.Watches = watches

		catalogs = append(catalogs, catalog)
	}

	return &IcebergModel{Catalogs: catalogs}
}

// name is optional, so two unnamed catalogs would collide on name alone; adding
// type narrows it, and ReorderByKey's positional fallback keeps it loss-safe.
func icebergCatalogKey(name, catalogType string) string {
	return name + "\x1f" + catalogType
}

func ptrString(s *string) string {
	if s != nil {
		return *s
	}
	return ""
}

// Reorders the API catalogs (and each catalog's watches) into the user's configured
// order to avoid drift. Mutates spec in place.
func reorderIceberg(model *IcebergModel, spec *sdk.AWSEnvHostedSpecFragment_Iceberg) {
	if model == nil || spec == nil {
		return
	}

	spec.Catalogs = common.ReorderByKey(model.Catalogs, spec.Catalogs,
		func(m IcebergCatalogModel) string {
			return icebergCatalogKey(m.Name.ValueString(), m.Type.ValueString())
		},
		func(s *sdk.AWSEnvHostedSpecFragment_Iceberg_Catalogs) string {
			return icebergCatalogKey(ptrString(s.Name), string(s.Type))
		},
	)

	for _, mc := range model.Catalogs {
		for _, sc := range spec.Catalogs {
			if icebergCatalogKey(mc.Name.ValueString(), mc.Type.ValueString()) != icebergCatalogKey(ptrString(sc.Name), string(sc.Type)) {
				continue
			}
			sc.Watches = common.ReorderByKey(mc.Watches, sc.Watches,
				func(m IcebergCatalogWatchModel) string { return m.Table.ValueString() },
				func(s *sdk.AWSEnvHostedSpecFragment_Iceberg_Catalogs_Watches) string { return s.Table },
			)
			break
		}
	}
}

func assumableRolesToModel(input []*sdk.AWSEnvHostedSpecFragment_AssumableRoles) []common.AssumableRoleModel {
	var roles []common.AssumableRoleModel
	for _, r := range input {
		roles = append(roles, common.AssumableRoleModel{RoleArn: types.StringValue(r.RoleArn)})
	}
	return roles
}
