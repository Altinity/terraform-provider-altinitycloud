package env

import (
	"context"

	common "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/common"
	"github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type K8SEnvModel struct {
	Id                    types.String                    `tfsdk:"id"`
	Name                  types.String                    `tfsdk:"name"`
	CustomDomain          types.String                    `tfsdk:"custom_domain"`
	CustomDomains         types.List                      `tfsdk:"custom_domains"`
	LoadBalancers         *LoadBalancersModel             `tfsdk:"load_balancers"`
	LoadBalancingStrategy types.String                    `tfsdk:"load_balancing_strategy"`
	Distribution          types.String                    `tfsdk:"distribution"`
	NodeGroups            []NodeGroupsModel               `tfsdk:"node_groups"`
	CustomNodeTypes       []NodeTypeModel                 `tfsdk:"custom_node_types"`
	StorageClasses        []StorageClassModel             `tfsdk:"storage_classes"`
	Logs                  *LogsModel                      `tfsdk:"logs"`
	Metrics               *MetricsModel                   `tfsdk:"metrics"`
	MaintenanceWindows    []common.MaintenanceWindowModel `tfsdk:"maintenance_windows"`
	MetricsEndpoint       *common.MetricsEndpointModel    `tfsdk:"metrics_endpoint"`
	Datadog               *common.DatadogModel            `tfsdk:"datadog"`
	MFA                   types.Bool                      `tfsdk:"mfa"`

	SpecRevision types.Int64 `tfsdk:"spec_revision"`
}

// Split models: `timeouts` and the delete flags only exist on the resource schema and the framework requires an exact struct/schema match.
type K8SEnvResourceModel struct {
	K8SEnvModel
	ForceDestroy                 types.Bool     `tfsdk:"force_destroy"`
	ForceDestroyClusters         types.Bool     `tfsdk:"force_destroy_clusters"`
	SkipDeprovisionOnDestroy     types.Bool     `tfsdk:"skip_deprovision_on_destroy"`
	AllowDeleteWhileDisconnected types.Bool     `tfsdk:"allow_delete_while_disconnected"`
	Timeouts                     timeouts.Value `tfsdk:"timeouts"`
}

type K8SEnvDataSourceModel struct {
	K8SEnvModel
}

type LogsModel struct {
	Storage StorageModel `tfsdk:"storage"`
}

type MetricsModel struct {
	RetentionPeriodInDays types.Int64 `tfsdk:"retention_period_in_days"`
}

type StorageModel struct {
	S3  *S3StorageModel  `tfsdk:"s3"`
	GCS *GCSStorageModel `tfsdk:"gcs"`
}

type S3StorageModel struct {
	BucketName types.String `tfsdk:"bucket_name"`
	Region     types.String `tfsdk:"region"`
}

type GCSStorageModel struct {
	BucketName types.String `tfsdk:"bucket_name"`
}

type NodeGroupsModel struct {
	Name            types.String           `tfsdk:"name"`
	NodeType        types.String           `tfsdk:"node_type"`
	CapacityPerZone types.Int64            `tfsdk:"capacity_per_zone"`
	Reservations    types.Set              `tfsdk:"reservations"`
	Zones           types.List             `tfsdk:"zones"`
	Tolerations     []TolerationModel      `tfsdk:"tolerations"`
	NodeSelector    []common.KeyValueModel `tfsdk:"selector"`
}

type NodeTypeModel struct {
	Name                  types.String  `tfsdk:"name"`
	CPUAllocatable        types.Float64 `tfsdk:"cpu_allocatable"`
	MEMAllocatableInBytes types.Float64 `tfsdk:"mem_allocatable_in_bytes"`
}

type StorageClassModel struct {
	Name types.String `tfsdk:"name"`
}

type TolerationModel struct {
	Key      types.String `tfsdk:"key"`
	Value    types.String `tfsdk:"value"`
	Effect   types.String `tfsdk:"effect"`
	Operator types.String `tfsdk:"operator"`
}

type LoadBalancersModel struct {
	Public   *PublicLoadBalancerModel   `tfsdk:"public"`
	Internal *InternalLoadBalancerModel `tfsdk:"internal"`
}

type PublicLoadBalancerModel struct {
	Enabled        types.Bool             `tfsdk:"enabled"`
	SourceIPRanges []types.String         `tfsdk:"source_ip_ranges"`
	Annotations    []common.KeyValueModel `tfsdk:"annotations"`
}

type InternalLoadBalancerModel struct {
	Enabled        types.Bool             `tfsdk:"enabled"`
	SourceIPRanges []types.String         `tfsdk:"source_ip_ranges"`
	Annotations    []common.KeyValueModel `tfsdk:"annotations"`
}

func (e K8SEnvModel) toSDK(ctx context.Context) (client.CreateK8SEnvInput, client.UpdateK8SEnvInput, diag.Diagnostics) {
	var allDiags diag.Diagnostics

	nodeGroups, diags := nodeGroupsToSDK(ctx, e.NodeGroups)
	allDiags.Append(diags...)
	customNodeTypes := nodeTypesToSDK(e.CustomNodeTypes)
	storageClasses := storageClassesToSDK(e.StorageClasses)
	loadBalancers := loadBalancersToSDK(e.LoadBalancers)
	logs := logsToSDK(e.Logs)
	maintenanceWindows := common.MaintenanceWindowsToSDK(e.MaintenanceWindows)
	loadBalancingStrategy := (*client.LoadBalancingStrategy)(e.LoadBalancingStrategy.ValueStringPointer())
	metrics := metricsToSDK(e.Metrics)
	metricsEndpoint := common.MetricsEndpointToSDK(e.MetricsEndpoint)
	datadog := common.DatadogToSDK(e.Datadog)
	distribution := client.K8SDistribution(e.Distribution.ValueString())
	customDomain, customDomains, diags := common.CustomDomainsToSDK(ctx, e.CustomDomain, e.CustomDomains)
	allDiags.Append(diags...)

	create := client.CreateK8SEnvInput{
		Name: e.Name.ValueString(),
		Spec: &client.CreateK8SEnvSpecInput{
			Distribution:          distribution,
			CustomDomain:          customDomain,
			CustomDomains:         customDomains,
			LoadBalancingStrategy: loadBalancingStrategy,
			LoadBalancers:         loadBalancers,
			NodeGroups:            nodeGroups,
			CustomNodeTypes:       customNodeTypes,
			StorageClasses:        storageClasses,
			Logs:                  logs,
			Metrics:               metrics,
			MaintenanceWindows:    maintenanceWindows,
			MetricsEndpoint:       metricsEndpoint,
			Datadog:               datadog,
			Mfa:                   e.MFA.ValueBoolPointer(),
		},
	}

	strategy := client.UpdateStrategyReplace
	update := client.UpdateK8SEnvInput{
		Name:           e.Name.ValueString(),
		UpdateStrategy: &strategy,
		Spec: &client.UpdateK8SEnvSpecInput{
			CustomDomain:          customDomain,
			CustomDomains:         customDomains,
			LoadBalancingStrategy: loadBalancingStrategy,
			LoadBalancers:         loadBalancers,
			NodeGroups:            nodeGroups,
			CustomNodeTypes:       customNodeTypes,
			StorageClasses:        storageClasses,
			Logs:                  logs,
			Metrics:               metrics,
			MaintenanceWindows:    maintenanceWindows,
			MetricsEndpoint:       metricsEndpoint,
			Datadog:               datadog,
			Mfa:                   e.MFA.ValueBoolPointer(),
		},
	}

	return create, update, allDiags
}

func (model *K8SEnvModel) toModel(name string, specRevision int64, spec client.K8SEnvSpecFragment) diag.Diagnostics {
	var allDiags diag.Diagnostics

	model.Name = types.StringValue(name)
	customDomain, customDomains, diags := common.CustomDomainsToModel(model.CustomDomains, spec.CustomDomain, spec.CustomDomains)
	allDiags.Append(diags...)
	model.CustomDomain = customDomain
	model.CustomDomains = customDomains
	model.LoadBalancingStrategy = types.StringValue(string(spec.LoadBalancingStrategy))
	// API may return list fields out of config order, which would drift.
	spec.CustomNodeTypes = common.ReorderByKey(model.CustomNodeTypes, spec.CustomNodeTypes,
		func(m NodeTypeModel) string { return m.Name.ValueString() },
		func(s *client.K8SEnvSpecFragment_CustomNodeTypes) string { return s.Name },
	)
	model.CustomNodeTypes = nodeTypesToModel(spec.CustomNodeTypes)
	spec.StorageClasses = common.ReorderByKey(model.StorageClasses, spec.StorageClasses,
		func(m StorageClassModel) string { return m.Name.ValueString() },
		func(s *client.K8SEnvSpecFragment_StorageClasses) string { return s.Name },
	)
	model.StorageClasses = storageClassesToModel(spec.StorageClasses)
	nodeGroups, diags := nodeGroupsToModel(spec.NodeGroups)
	allDiags.Append(diags...)
	model.NodeGroups = nodeGroups
	model.LoadBalancers = loadBalancersToModel(spec.LoadBalancers, model.LoadBalancers)
	model.Logs = logsToModel(spec.Logs)
	spec.MaintenanceWindows = common.ReorderByKey(model.MaintenanceWindows, spec.MaintenanceWindows,
		func(m common.MaintenanceWindowModel) string { return m.Name.ValueString() },
		func(s *client.K8SEnvSpecFragment_MaintenanceWindows) string { return s.Name },
	)
	model.MaintenanceWindows = common.MaintenanceWindowsToModel(spec.MaintenanceWindows)
	model.Metrics = metricsToModel(spec.Metrics)
	model.MetricsEndpoint = common.MetricsEndpointToModel(model.MetricsEndpoint, spec.MetricsEndpoint.Enabled, spec.MetricsEndpoint.SourceIPRanges)
	model.Datadog = common.DatadogToModel(model.Datadog, spec.Datadog.Enabled, spec.Datadog.Domain, spec.Datadog.LogsEnabled, spec.Datadog.MetricsEnabled)
	model.Distribution = types.StringValue(string(spec.Distribution))
	model.SpecRevision = types.Int64Value(specRevision)
	model.MFA = types.BoolValue(spec.Mfa)

	return allDiags
}

func loadBalancersToSDK(loadBalancers *LoadBalancersModel) *client.K8SEnvLoadBalancersSpecInput {
	if loadBalancers == nil {
		return nil
	}

	var public *client.K8SEnvLoadBalancerPublicSpecInput
	var internal *client.K8SEnvLoadBalancerInternalSpecInput

	if loadBalancers.Public != nil {
		public = &client.K8SEnvLoadBalancerPublicSpecInput{
			Enabled:        loadBalancers.Public.Enabled.ValueBoolPointer(),
			Annotations:    common.KeyValueToSDK(loadBalancers.Public.Annotations),
			SourceIPRanges: common.ListStringToSDK(loadBalancers.Public.SourceIPRanges),
		}
	}

	if loadBalancers.Internal != nil {
		internal = &client.K8SEnvLoadBalancerInternalSpecInput{
			Enabled:        loadBalancers.Internal.Enabled.ValueBoolPointer(),
			Annotations:    common.KeyValueToSDK(loadBalancers.Internal.Annotations),
			SourceIPRanges: common.ListStringToSDK(loadBalancers.Internal.SourceIPRanges),
		}
	}

	return &client.K8SEnvLoadBalancersSpecInput{
		Public:   public,
		Internal: internal,
	}
}

func reorderAnnotations(config, items []common.KeyValueModel) []common.KeyValueModel {
	key := func(m common.KeyValueModel) string { return m.Key.ValueString() }
	return common.ReorderByKey(config, items, key, key)
}

func loadBalancersToModel(loadBalancers client.K8SEnvSpecFragment_LoadBalancers, config *LoadBalancersModel) *LoadBalancersModel {
	model := &LoadBalancersModel{
		Public:   &PublicLoadBalancerModel{},
		Internal: &InternalLoadBalancerModel{},
	}

	// TODO: Create helper to extract annotations and source ip ranges
	var publicAnnotations []common.KeyValueModel
	for _, a := range loadBalancers.Public.Annotations {
		publicAnnotations = append(publicAnnotations, common.KeyValueModel{
			Key:   types.StringValue(a.Key),
			Value: types.StringValue(a.Value),
		})
	}

	var publicSourceIpRanges []types.String
	for _, s := range loadBalancers.Public.SourceIPRanges {
		publicSourceIpRanges = append(publicSourceIpRanges, types.StringValue(s))
	}

	model.Public.Enabled = types.BoolValue(loadBalancers.Public.Enabled)
	if config != nil && config.Public != nil {
		publicAnnotations = reorderAnnotations(config.Public.Annotations, publicAnnotations)
	}
	model.Public.Annotations = publicAnnotations
	model.Public.SourceIPRanges = publicSourceIpRanges

	var internalAnnotations []common.KeyValueModel
	for _, element := range loadBalancers.Internal.Annotations {
		internalAnnotations = append(internalAnnotations, common.KeyValueModel{
			Key:   types.StringValue(element.Key),
			Value: types.StringValue(element.Value),
		})
	}

	var internalSourceIpRanges []types.String
	for _, s := range loadBalancers.Internal.SourceIPRanges {
		internalSourceIpRanges = append(internalSourceIpRanges, types.StringValue(s))
	}

	model.Internal.Enabled = types.BoolValue(loadBalancers.Internal.Enabled)
	if config != nil && config.Internal != nil {
		internalAnnotations = reorderAnnotations(config.Internal.Annotations, internalAnnotations)
	}
	model.Internal.Annotations = internalAnnotations
	model.Internal.SourceIPRanges = internalSourceIpRanges

	return model
}

func nodeGroupsToSDK(ctx context.Context, nodeGroups []NodeGroupsModel) ([]*client.K8SEnvNodeGroupSpecInput, diag.Diagnostics) {
	var allDiags diag.Diagnostics
	var sdkNodeGroups []*client.K8SEnvNodeGroupSpecInput
	for _, np := range nodeGroups {
		var tolerations []*client.NodeTolerationSpecInput
		for _, toleration := range np.Tolerations {
			tolerations = append(tolerations, &client.NodeTolerationSpecInput{
				Key:      toleration.Key.ValueString(),
				Value:    toleration.Value.ValueString(),
				Operator: (client.NodeTolerationOperator)(toleration.Operator.ValueString()),
				Effect:   (client.NodeTolerationEffect)(toleration.Effect.ValueString()),
			})
		}

		// TODO: Use generic helper to extract key value models
		var selector []*client.KeyValueInput
		for _, ns := range np.NodeSelector {
			selector = append(selector, &client.KeyValueInput{
				Key:   ns.Key.ValueString(),
				Value: ns.Value.ValueString(),
			})
		}

		var reservations []client.NodeReservation
		if !np.Reservations.IsUnknown() && !np.Reservations.IsNull() {
			diags := np.Reservations.ElementsAs(ctx, &reservations, false)
			allDiags.Append(diags...)
		}

		var zones []string
		if !np.Zones.IsUnknown() && !np.Zones.IsNull() {
			diags := np.Zones.ElementsAs(ctx, &zones, false)
			allDiags.Append(diags...)
		}

		sdkNodeGroups = append(sdkNodeGroups, &client.K8SEnvNodeGroupSpecInput{
			Name:            np.Name.ValueStringPointer(),
			NodeType:        np.NodeType.ValueString(),
			CapacityPerZone: np.CapacityPerZone.ValueInt64(),
			Zones:           zones,
			Tolerations:     tolerations,
			Selector:        selector,
			Reservations:    reservations,
		})
	}

	return sdkNodeGroups, allDiags
}

func nodeGroupsToModel(nodeGroups []*client.K8SEnvSpecFragment_NodeGroups) ([]NodeGroupsModel, diag.Diagnostics) {
	var allDiags diag.Diagnostics
	var modelNodeGroups []NodeGroupsModel
	for _, np := range nodeGroups {

		var tolerations []TolerationModel
		for _, toleration := range np.Tolerations {
			tolerations = append(tolerations, TolerationModel{
				Key:      types.StringValue(toleration.Key),
				Value:    types.StringValue(toleration.Value),
				Operator: types.StringValue(string(toleration.Operator)),
				Effect:   types.StringValue(string(toleration.Effect)),
			})
		}

		var nodeSelector []common.KeyValueModel
		for _, ns := range np.Selector {
			nodeSelector = append(nodeSelector, common.KeyValueModel{
				Key:   types.StringValue(ns.Key),
				Value: types.StringValue(ns.Value),
			})
		}

		zones, diags := common.ListToModel(np.Zones)
		allDiags.Append(diags...)
		reservations, diags := common.ReservationsToModel(np.Reservations)
		allDiags.Append(diags...)

		modelNodeGroups = append(modelNodeGroups, NodeGroupsModel{
			Name:            types.StringValue(np.Name),
			NodeType:        types.StringValue(np.NodeType),
			CapacityPerZone: types.Int64Value(np.CapacityPerZone),
			Zones:           zones,
			Reservations:    reservations,
			Tolerations:     tolerations,
			NodeSelector:    nodeSelector,
		})
	}

	return modelNodeGroups, allDiags
}

func nodeTypesToSDK(nodeTypes []NodeTypeModel) []*client.K8SEnvCustomNodeTypeSpecInput {
	var sdkNodeTypes []*client.K8SEnvCustomNodeTypeSpecInput
	for _, nt := range nodeTypes {
		sdkNodeTypes = append(sdkNodeTypes, &client.K8SEnvCustomNodeTypeSpecInput{
			Name:                  nt.Name.ValueString(),
			CPUAllocatable:        nt.CPUAllocatable.ValueFloat64(),
			MemAllocatableInBytes: nt.MEMAllocatableInBytes.ValueFloat64(),
		})
	}

	return sdkNodeTypes
}

func nodeTypesToModel(nodeTypes []*client.K8SEnvSpecFragment_CustomNodeTypes) []NodeTypeModel {
	var modelNodeTypes []NodeTypeModel
	for _, nt := range nodeTypes {
		modelNodeTypes = append(modelNodeTypes, NodeTypeModel{
			Name:                  types.StringValue(nt.Name),
			CPUAllocatable:        types.Float64Value(nt.CPUAllocatable),
			MEMAllocatableInBytes: types.Float64Value(float64(nt.MemAllocatableInBytes)),
		})
	}

	return modelNodeTypes
}

func storageClassesToSDK(storageClasses []StorageClassModel) []*client.K8SEnvStorageClassSpecInput {
	var sdkStorageClasses []*client.K8SEnvStorageClassSpecInput
	for _, sc := range storageClasses {
		sdkStorageClasses = append(sdkStorageClasses, &client.K8SEnvStorageClassSpecInput{
			Name: sc.Name.ValueString(),
		})
	}

	return sdkStorageClasses
}

// Empty API list (discovered from the cluster) maps to null so an omitted attribute stays consistent.
func storageClassesToModel(storageClasses []*client.K8SEnvSpecFragment_StorageClasses) []StorageClassModel {
	var modelStorageClasses []StorageClassModel
	for _, sc := range storageClasses {
		modelStorageClasses = append(modelStorageClasses, StorageClassModel{
			Name: types.StringValue(sc.Name),
		})
	}

	return modelStorageClasses
}

// Data sources have no omitted attribute to stay consistent with, so the API's empty list is exposed as-is.
func dataSourceStorageClassesToModel(storageClasses []*client.K8SEnvSpecFragment_StorageClasses) []StorageClassModel {
	if model := storageClassesToModel(storageClasses); len(model) > 0 {
		return model
	}

	return []StorageClassModel{}
}

func logsToSDK(logs *LogsModel) *client.K8SEnvLogsSpecInput {
	if logs == nil {
		return nil
	}

	var model = &client.K8SEnvLogsSpecInput{
		Storage: &client.K8SEnvSpecLogsStorageSpecInput{},
	}
	if logs.Storage.S3 != nil {
		model.Storage.S3 = &client.K8SEnvSpecLogsStorageS3SpecInput{
			BucketName: logs.Storage.S3.BucketName.ValueStringPointer(),
			Region:     logs.Storage.S3.Region.ValueStringPointer(),
		}
	}

	if logs.Storage.GCS != nil {
		model.Storage.Gcs = &client.K8SEnvSpecLogsStorageGCSSpecInput{
			BucketName: logs.Storage.GCS.BucketName.ValueStringPointer(),
		}
	}

	return model
}

func logsToModel(logs client.K8SEnvSpecFragment_Logs) *LogsModel {
	var model = &LogsModel{Storage: StorageModel{}}
	if logs.Storage.S3 != nil {
		model.Storage.S3 = &S3StorageModel{
			BucketName: types.StringPointerValue(logs.Storage.S3.BucketName),
			Region:     types.StringPointerValue(logs.Storage.S3.Region),
		}
	}

	if logs.Storage.Gcs != nil {
		model.Storage.GCS = &GCSStorageModel{
			BucketName: types.StringPointerValue(logs.Storage.Gcs.BucketName),
		}
	}

	return model
}

func metricsToSDK(metrics *MetricsModel) *client.K8SEnvMetricsSpecInput {
	if metrics == nil {
		return nil
	}

	return &client.K8SEnvMetricsSpecInput{
		RetentionPeriodInDays: metrics.RetentionPeriodInDays.ValueInt64Pointer(),
	}
}

func metricsToModel(metrics client.K8SEnvSpecFragment_Metrics) *MetricsModel {
	return &MetricsModel{
		RetentionPeriodInDays: types.Int64PointerValue(metrics.RetentionPeriodInDays),
	}
}

// User-set name is the unique identity; otherwise name is server-computed, so match on node_type.
func nodeGroupMatches(m NodeGroupsModel, s *client.K8SEnvSpecFragment_NodeGroups) bool {
	if name := m.Name.ValueString(); name != "" {
		return name == s.Name
	}
	return m.NodeType.ValueString() == s.NodeType
}

// Composite identity from all fields so entries sharing a key don't collapse; \x1f can't appear in these values.
func selectorKey(key, value string) string {
	return key + "\x1f" + value
}

func tolerationKey(key, value, operator, effect string) string {
	return key + "\x1f" + value + "\x1f" + operator + "\x1f" + effect
}

func reorderNodeGroups(ctx context.Context, model []NodeGroupsModel, items []*client.K8SEnvSpecFragment_NodeGroups) ([]*client.K8SEnvSpecFragment_NodeGroups, diag.Diagnostics) {
	var allDiags diag.Diagnostics
	ordered := make([]*client.K8SEnvSpecFragment_NodeGroups, 0, len(items))
	used := make([]bool, len(items))

	for _, ng := range model {
		for i, item := range items {
			if !used[i] && nodeGroupMatches(ng, item) {
				ordered = append(ordered, item)
				used[i] = true
				break
			}
		}
	}
	for i, item := range items {
		if !used[i] {
			ordered = append(ordered, item)
		}
	}

	for _, ng := range model {
		for _, apiGroup := range ordered {
			if nodeGroupMatches(ng, apiGroup) {
				zones, diags := common.ReorderList(ctx, ng.Zones, apiGroup.Zones)
				allDiags.Append(diags...)
				if !diags.HasError() {
					apiGroup.Zones = zones
				}
				apiGroup.Selector = common.ReorderByKey(ng.NodeSelector, apiGroup.Selector,
					func(m common.KeyValueModel) string { return selectorKey(m.Key.ValueString(), m.Value.ValueString()) },
					func(s *client.K8SEnvSpecFragment_NodeGroups_Selector) string { return selectorKey(s.Key, s.Value) },
				)
				apiGroup.Tolerations = common.ReorderByKey(ng.Tolerations, apiGroup.Tolerations,
					func(m TolerationModel) string {
						return tolerationKey(m.Key.ValueString(), m.Value.ValueString(), m.Operator.ValueString(), m.Effect.ValueString())
					},
					func(s *client.K8SEnvSpecFragment_NodeGroups_Tolerations) string {
						return tolerationKey(s.Key, s.Value, string(s.Operator), string(s.Effect))
					},
				)
				break
			}
		}
	}

	return ordered, allDiags
}
