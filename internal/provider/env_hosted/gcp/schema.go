package hosted_env

import (
	"context"

	"github.com/MakeNowJust/heredoc/v2"
	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/common"
	hosted "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env_hosted/common"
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

func (r *GCPEnvHostedResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = rschema.Schema{
		MarkdownDescription: heredoc.Doc(`Altinity-hosted GCP environment resource. The environment runs in a GCP project owned by Altinity.`) + "\n\n" + common.HOSTED_DISABLED_BY_DEFAULT_DESCRIPTION,
		Attributes: map[string]rschema.Attribute{
			"id":                          common.IDAttribute,
			"name":                        common.NameAttribute,
			"region":                      common.GetRegionAttribute(true, false, false, common.GCP_REGION_DESCRIPTION),
			"cidr":                        hosted.GetCIDRAttribute(common.HOSTED_GCP_CIDR_DESCRIPTION),
			"zones":                       hosted.GetZoneIDsAttribute(true, false, false, common.HOSTED_GCP_ZONES_DESCRIPTION),
			"custom_domains":              hosted.GetCustomDomainsAttribute(false, true, false, common.HOSTED_GCP_CUSTOM_DOMAINS_DESCRIPTION),
			"load_balancers":              getLoadBalancersAttribute(false, true, true),
			"node_groups":                 common.GetNodeGroupsAttribute(true, false, false, common.GCP_NODE_GROUP_NODE_TYPE_DESCRIPTION),
			"maintenance_windows":         common.GetMaintenanceWindowAttribute(false, true, false),
			"private_service_consumers":   getPrivateServiceConsumersAttribute(false, true, false),
			"private_service_connections": getPrivateServiceConnectionsAttribute(false, true, false),
			"metrics_endpoint":            common.GetMetricsEndpointAttribute(false, true, true),
			"datadog":                     common.GetDatadogAttribute(false, true, false),
			"mfa":                         common.GetMFAAttribute(false, true, true),
			"clickhouse_clusters":         getClickHouseClustersAttribute(false, true, false),
			"clickhouse_keepers":          getClickHouseKeepersAttribute(false, true, false),

			"spec_revision":                   common.SpecRevisionAttribute,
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

func (d *GCPEnvHostedDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dschema.Schema{
		MarkdownDescription: heredoc.Doc(`Altinity-hosted GCP environment data source.`) + "\n\n" + common.HOSTED_DISABLED_BY_DEFAULT_DESCRIPTION,
		Attributes: map[string]dschema.Attribute{
			"id":                          common.IDAttribute,
			"name":                        common.NameAttribute,
			"region":                      common.GetRegionAttribute(false, false, true, common.GCP_REGION_DESCRIPTION),
			"cidr":                        hosted.GetCIDRAttribute(common.HOSTED_GCP_CIDR_DESCRIPTION),
			"zones":                       hosted.GetZoneIDsAttribute(false, false, true, common.HOSTED_GCP_ZONES_DESCRIPTION),
			"custom_domains":              hosted.GetCustomDomainsAttribute(false, false, true, common.HOSTED_GCP_CUSTOM_DOMAINS_DESCRIPTION),
			"load_balancers":              getLoadBalancersAttribute(false, false, true),
			"node_groups":                 common.GetNodeGroupsAttribute(false, false, true, common.GCP_NODE_GROUP_NODE_TYPE_DESCRIPTION),
			"maintenance_windows":         common.GetMaintenanceWindowAttribute(false, false, true),
			"private_service_consumers":   getPrivateServiceConsumersAttribute(false, false, true),
			"private_service_connections": getPrivateServiceConnectionsAttribute(false, false, true),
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
				"public": common.LoadBalancerDefaultObject,
			}),
		},
		Attributes: map[string]rschema.Attribute{
			"public": rschema.SingleNestedAttribute{
				Optional:            true,
				Computed:            true,
				Default:             objectdefault.StaticValue(common.LoadBalancerDefaultObject),
				MarkdownDescription: common.LOAD_BALANCER_PUBLIC_DESCRIPTION,
				Attributes: map[string]rschema.Attribute{
					"enabled":          common.EnabledAttribute,
					"source_ip_ranges": common.SourceIPRangesAttribute,
				},
			},
		},
	}
}

func getPrivateServiceConsumersAttribute(required, optional, computed bool) rschema.ListAttribute {
	attribute := rschema.ListAttribute{
		ElementType:         types.StringType,
		Required:            required,
		Optional:            optional,
		Computed:            computed,
		MarkdownDescription: common.GCP_PRIVATE_SERVICE_CONSUMERS_DESCRIPTION,
	}

	if optional || required {
		attribute.Validators = []validator.List{
			listvalidator.SizeAtLeast(1),
		}
	}

	return attribute
}

func getPrivateServiceConnectionsAttribute(required, optional, computed bool) rschema.SetNestedAttribute {
	attribute := rschema.SetNestedAttribute{
		Optional:            optional,
		Required:            required,
		Computed:            computed,
		MarkdownDescription: common.GCP_PRIVATE_SERVICE_CONNECTIONS_DESCRIPTION,
		NestedObject: rschema.NestedAttributeObject{
			Attributes: map[string]rschema.Attribute{
				"name": rschema.StringAttribute{
					Required:            true,
					MarkdownDescription: common.HOSTED_GCP_PRIVATE_SERVICE_CONNECTION_NAME_DESCRIPTION,
				},
				"target": rschema.StringAttribute{
					Required:            true,
					MarkdownDescription: common.GCP_PRIVATE_SERVICE_CONNECTION_TARGET_DESCRIPTION,
				},
			},
		},
	}

	if optional || required {
		attribute.Validators = []validator.Set{
			setvalidator.SizeAtLeast(1),
			validators.UniquePrivateServiceConnectionNames(),
		}
	}

	return attribute
}

func getClickHouseClustersAttribute(required, optional, computed bool) rschema.MapNestedAttribute {
	clusters := common.GetClickHouseClustersAttribute(required, optional, computed, map[string]rschema.Attribute{
		"machine_type": common.GetClickHouseNodeTypeAttribute(common.CLICKHOUSE_CLUSTER_INSTANCE_TYPE_DESCRIPTION),
		"disk":         common.GetClickHouseDiskAttribute(nil),
		"extra_disks":  common.GetClickHouseExtraDisksAttribute(nil),
	})
	if image, ok := clusters.NestedObject.Attributes["image"].(rschema.StringAttribute); ok {
		image.MarkdownDescription = common.HOSTED_CLICKHOUSE_CLUSTER_IMAGE_DESCRIPTION
		clusters.NestedObject.Attributes["image"] = image
	}
	if users, ok := clusters.NestedObject.Attributes["users"].(rschema.MapNestedAttribute); ok {
		delete(users.NestedObject.Attributes, "networks")
	}
	return clusters
}

func getClickHouseKeepersAttribute(required, optional, computed bool) rschema.MapNestedAttribute {
	return common.GetClickHouseKeepersAttribute(required, optional, computed, map[string]rschema.Attribute{
		"machine_type": common.GetClickHouseNodeTypeAttribute(common.CLICKHOUSE_KEEPER_INSTANCE_TYPE_DESCRIPTION),
		"disk":         common.GetClickHouseDiskAttribute(nil),
	})
}
