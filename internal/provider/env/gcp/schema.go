package env

import (
	"context"

	"github.com/MakeNowJust/heredoc/v2"
	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/common"
	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/modifiers"
	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/validators"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func (r *GCPEnvResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = rschema.Schema{
		MarkdownDescription: heredoc.Doc(`Bring Your Own Cloud (BYOC) GCP environment resource.`),
		Attributes: map[string]rschema.Attribute{
			"id":                          common.IDAttribute,
			"name":                        common.NameAttribute,
			"custom_domain":               common.GetCommonCustomDomainAttribute(false, true, false),
			"custom_domains":              common.GetCommonCustomDomainsAttribute(false, true, false),
			"load_balancers":              getLoadBalancersAttribute(false, true, true),
			"load_balancing_strategy":     common.GetLoadBalancingStrategyAttribute(false, true, true),
			"maintenance_windows":         common.GetMaintenanceWindowAttribute(false, true, false),
			"cidr":                        common.GetCIDRAttribute(true, false, false),
			"zones":                       common.GetZonesAttribute(false, true, true, common.GCP_ZONES_DESCRIPTION),
			"node_groups":                 common.GetNodeGroupsAttribute(true, false, false, common.GCP_NODE_GROUP_NODE_TYPE_DESCRIPTION),
			"region":                      common.GetRegionAttribute(true, false, false, common.GCP_REGION_DESCRIPTION),
			"gcp_project_id":              getGCPProjectIDAttribute(true, false, false),
			"peering_connections":         getPeeringConnectionsAttribute(false, true, false),
			"private_service_consumers":   getPrivateServiceConsumersAttribute(false, true, false),
			"private_service_connections": getPrivateServiceConnectionsAttribute(false, true, false),
			"labels":                      getLabelsAttribute(false, true, false),
			"metrics_endpoint":            common.GetMetricsEndpointAttribute(false, true, true),
			"datadog":                     common.GetDatadogAttribute(false, true, false),
			"mfa":                         common.GetMFAAttribute(false, true, true),
			"clickhouse_clusters":         getClickHouseClustersAttribute(false, true, false),
			"clickhouse_keepers":          getClickHouseKeepersAttribute(false, true, false),
			"spec_revision":               common.SpecRevisionAttribute,

			"force_destroy":                   common.GetForceDestroyAttribute(false, true, true),
			"force_destroy_clusters":          common.GetForceDestroyClustersAttribute(false, true, true),
			"skip_deprovision_on_destroy":     common.GetSkipProvisioningOnDestroyAttribute(false, true, true),
			"allow_delete_while_disconnected": common.GetAllowDeleteWhileDisconnectedAttribute(false, true, true),
			"allow_clickhouse_data_loss":      common.GetAllowClickHouseDataLossAttribute(),
		},
		Blocks: map[string]rschema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Delete: true,
			}),
		},
	}
}

func (d *GCPEnvDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dschema.Schema{
		MarkdownDescription: heredoc.Doc(`Bring Your Own Cloud (BYOC) GCP environment data source.`),
		Attributes: map[string]dschema.Attribute{
			"id":                          common.IDAttribute,
			"name":                        common.NameAttribute,
			"custom_domain":               common.GetCommonCustomDomainAttribute(false, false, true),
			"custom_domains":              common.GetCommonCustomDomainsAttribute(false, false, true),
			"load_balancers":              getLoadBalancersAttribute(false, false, true),
			"load_balancing_strategy":     common.GetLoadBalancingStrategyAttribute(false, false, true),
			"maintenance_windows":         common.GetMaintenanceWindowAttribute(false, false, true),
			"cidr":                        common.GetCIDRAttribute(false, false, true),
			"zones":                       common.GetZonesAttribute(false, false, true, common.GCP_ZONES_DESCRIPTION),
			"node_groups":                 common.GetNodeGroupsAttribute(false, false, true, common.GCP_NODE_GROUP_NODE_TYPE_DESCRIPTION),
			"gcp_project_id":              getGCPProjectIDAttribute(false, false, true),
			"region":                      common.GetRegionAttribute(false, false, true, common.GCP_REGION_DESCRIPTION),
			"peering_connections":         getPeeringConnectionsAttribute(false, false, true),
			"private_service_consumers":   getPrivateServiceConsumersAttribute(false, false, true),
			"private_service_connections": getPrivateServiceConnectionsAttribute(false, false, true),
			"labels":                      getLabelsAttribute(false, false, true),
			"metrics_endpoint":            common.GetMetricsEndpointAttribute(false, false, true),
			"datadog":                     common.GetDatadogAttribute(false, false, true),
			"mfa":                         common.GetMFAAttribute(false, false, true),
			"clickhouse_clusters":         getClickHouseClustersAttribute(false, false, true),
			"clickhouse_keepers":          getClickHouseKeepersAttribute(false, false, true),
			"spec_revision":               common.SpecRevisionAttribute,
		},
	}
}

func getLoadBalancersAttribute(required, optional, computed bool) rschema.SingleNestedAttribute {
	return rschema.SingleNestedAttribute{
		Optional:            optional,
		Required:            required,
		Computed:            computed,
		MarkdownDescription: common.LOAD_BALANCER_DESCRIPTION,
		PlanModifiers: []planmodifier.Object{
			modifiers.DefaultObject(map[string]attr.Value{
				"public":   common.LoadBalancerDefaultObject,
				"internal": common.LoadBalancerDefaultObject,
			}),
		},
		Attributes: map[string]rschema.Attribute{
			"public": rschema.SingleNestedAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: common.LOAD_BALANCER_PUBLIC_DESCRIPTION,
				Default:             objectdefault.StaticValue(common.LoadBalancerDefaultObject),
				Attributes: map[string]rschema.Attribute{
					"enabled":          common.EnabledAttribute,
					"source_ip_ranges": common.SourceIPRangesAttribute,
				},
			},
			"internal": rschema.SingleNestedAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: common.LOAD_BALANCER_INTERNAL_DESCRIPTION,
				Default:             objectdefault.StaticValue(common.LoadBalancerDefaultObject),
				Attributes: map[string]rschema.Attribute{
					"enabled":          common.EnabledAttribute,
					"source_ip_ranges": common.SourceIPRangesAttribute,
				},
			},
		},
	}
}

func getGCPProjectIDAttribute(required, optional, computed bool) rschema.StringAttribute {
	return rschema.StringAttribute{
		Optional:            optional,
		Required:            required,
		Computed:            computed,
		MarkdownDescription: common.GCP_PROJECT_ID_DESCRIPTION,
		PlanModifiers: []planmodifier.String{
			modifiers.ImmutableString(),
		},
	}
}

func getPeeringConnectionsAttribute(required, optional, computed bool) rschema.ListNestedAttribute {
	return rschema.ListNestedAttribute{
		NestedObject:        peeringAttribute,
		Optional:            optional,
		Required:            required,
		Computed:            computed,
		MarkdownDescription: common.GCP_PEERING_CONNECTION_DESCRIPTION,
		Validators: []validator.List{
			listvalidator.SizeAtLeast(1),
		},
	}
}

func getPrivateServiceConnectionsAttribute(required, optional, computed bool) rschema.SetNestedAttribute {
	return rschema.SetNestedAttribute{
		NestedObject: rschema.NestedAttributeObject{
			Attributes: map[string]rschema.Attribute{
				"name": rschema.StringAttribute{
					Required:            true,
					MarkdownDescription: common.GCP_PRIVATE_SERVICE_CONNECTION_NAME_DESCRIPTION,
				},
				"target": rschema.StringAttribute{
					Required:            true,
					MarkdownDescription: common.GCP_PRIVATE_SERVICE_CONNECTION_TARGET_DESCRIPTION,
				},
				"alias": rschema.StringAttribute{
					Optional:            true,
					MarkdownDescription: common.GCP_PRIVATE_SERVICE_CONNECTION_ALIAS_DESCRIPTION,
				},
			},
		},
		Optional:            optional,
		Required:            required,
		Computed:            computed,
		MarkdownDescription: common.GCP_PRIVATE_SERVICE_CONNECTIONS_DESCRIPTION,
		Validators: []validator.Set{
			setvalidator.SizeAtLeast(1),
			validators.UniquePrivateServiceConnectionNames(),
		},
	}
}

func getLabelsAttribute(required, optional, computed bool) rschema.ListNestedAttribute {
	return common.GetTagsAttribute(required, optional, computed, common.GCP_LABELS_DESCRIPTION)
}

func getPrivateServiceConsumersAttribute(required, optional, computed bool) rschema.ListAttribute {
	return rschema.ListAttribute{
		ElementType:         types.StringType,
		Required:            required,
		Optional:            optional,
		Computed:            computed,
		MarkdownDescription: common.GCP_PRIVATE_SERVICE_CONSUMERS_DESCRIPTION,
	}
}

var peeringAttribute = rschema.NestedAttributeObject{
	Attributes: map[string]rschema.Attribute{
		"project_id": rschema.StringAttribute{
			Optional:            true,
			MarkdownDescription: common.GCP_PEERING_CONNECTION_PROJECT_ID_DESCRIPTION,
		},
		"network_name": rschema.StringAttribute{
			Required:            true,
			MarkdownDescription: common.GCP_PEERING_CONNECTION_NETWORK_NAME_DESCRIPTION,
		},
	},
}

func getClickHouseClustersAttribute(required, optional, computed bool) rschema.MapNestedAttribute {
	return common.GetClickHouseClustersAttribute(required, optional, computed, map[string]rschema.Attribute{
		"disk":         common.GetClickHouseDiskAttribute(nil),
		"extra_disks":  common.GetClickHouseExtraDisksAttribute(nil),
		"connectivity": common.GetClickHouseConnectivityAttribute(common.GCP_CLICKHOUSE_CLUSTER_SOURCE_IP_RANGES_DESCRIPTION),
	})
}

func getClickHouseKeepersAttribute(required, optional, computed bool) rschema.MapNestedAttribute {
	return common.GetClickHouseKeepersAttribute(required, optional, computed, map[string]rschema.Attribute{
		"disk": common.GetClickHouseDiskAttribute(nil),
	})
}
