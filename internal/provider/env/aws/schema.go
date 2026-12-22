package env

import (
	"context"
	"regexp"

	"github.com/MakeNowJust/heredoc/v2"
	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/common"
	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/modifiers"
	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/validators"
	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func (r *AWSEnvResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = rschema.Schema{
		MarkdownDescription: heredoc.Doc(`Bring Your Own Cloud (BYOC) AWS environment resource.`),
		Attributes: map[string]rschema.Attribute{
			"id":                              common.IDAttribute,
			"name":                            common.NameAttribute,
			"custom_domain":                   common.GetCommonCustomDomainAttribute(false, true, false),
			"custom_domains":                  common.GetCommonCustomDomainsAttribute(false, true, false),
			"load_balancers":                  getLoadBalancersAttribute(false, true, true),
			"load_balancing_strategy":         common.GetLoadBalancingStrategyAttribute(false, true, true),
			"maintenance_windows":             common.GetMaintenanceWindowAttribute(false, true, false),
			"cidr":                            common.GetCIDRAttribute(true, false, false),
			"zones":                           getZonesAttribute(false, true, true, common.AWS_ZONES_DESCRIPTION),
			"node_groups":                     common.GetNodeGroupsAttribute(true, false, false, common.AWS_NODE_GROUP_NODE_TYPE_DESCRIPTION),
			"aws_account_id":                  getAWSAccountIDAttribute(true, false, false),
			"region":                          common.GetRegionAttribute(true, false, false, common.AWS_REGION_DESCRIPTION),
			"nat":                             getNATAttribute(false, true, true),
			"peering_connections":             getPeeringConnectionsAttribute(false, true, false),
			"endpoints":                       getEndpointsAttribute(false, true, false),
			"tags":                            getTagsAttribute(false, true, false),
			"cloud_connect":                   getCloudConnectAttribute(false, true, true),
			"resource_prefix":                 getResourcePrefixAttribute(false, true, true),
			"permissions_boundary_policy_arn": getPermissionsBoundaryPolicyArnAttribute(false, true, false),
			"kms_key_arn":                     getKmsKeyArnAttribute(false, true, false),
			"external_buckets":                getExternalBucketsAttribute(false, true, false),
			"assumable_roles":                 common.GetAssumableRolesAttribute(false, true, false),
			"backups":                         getBackupStorageAttribute(false, true, false),
			"iceberg":                         getIcebergAttribute(false, true, false),
			"metrics_endpoint":                common.GetMetricsEndpointAttribute(false, true, true),
			"datadog":                         common.GetDatadogAttribute(false, true, false),
			"eks_logging":                     getEksLoggingAttribute(false, true, true),
			"mfa":                             common.GetMFAAttribute(false, true, true),
			"eks_access_entries":              getEksAccessEntriesAttribute(false, true, false),
			"clickhouse_clusters":             getClickHouseClustersAttribute(false, true, false),
			"clickhouse_keepers":              getClickHouseKeepersAttribute(false, true, false),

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

func (d *AWSEnvDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dschema.Schema{
		MarkdownDescription: heredoc.Doc(`Bring Your Own Cloud (BYOC) AWS environment data source.`),
		Attributes: map[string]dschema.Attribute{
			"id":                              common.IDAttribute,
			"name":                            common.NameAttribute,
			"custom_domain":                   common.GetCommonCustomDomainAttribute(false, false, true),
			"custom_domains":                  common.GetCommonCustomDomainsAttribute(false, false, true),
			"load_balancers":                  getLoadBalancersAttribute(false, false, true),
			"load_balancing_strategy":         common.GetLoadBalancingStrategyAttribute(false, false, true),
			"maintenance_windows":             common.GetMaintenanceWindowAttribute(false, false, true),
			"cidr":                            common.GetCIDRAttribute(false, false, true),
			"zones":                           getZonesAttribute(false, false, true, common.AWS_ZONES_DESCRIPTION),
			"node_groups":                     common.GetNodeGroupsAttribute(false, false, true, common.AWS_NODE_GROUP_NODE_TYPE_DESCRIPTION),
			"aws_account_id":                  getAWSAccountIDAttribute(false, false, true),
			"region":                          common.GetRegionAttribute(false, false, true, common.AWS_REGION_DESCRIPTION),
			"nat":                             getNATAttribute(false, false, true),
			"peering_connections":             getPeeringConnectionsAttribute(false, false, true),
			"endpoints":                       getEndpointsAttribute(false, false, true),
			"tags":                            getTagsAttribute(false, false, true),
			"cloud_connect":                   getCloudConnectAttribute(false, false, true),
			"permissions_boundary_policy_arn": getPermissionsBoundaryPolicyArnAttribute(false, false, true),
			"kms_key_arn":                     getKmsKeyArnAttribute(false, false, true),
			"resource_prefix":                 getResourcePrefixAttribute(false, false, true),
			"external_buckets":                getExternalBucketsAttribute(false, false, true),
			"assumable_roles":                 common.GetAssumableRolesAttribute(false, false, true),
			"backups":                         getBackupStorageAttribute(false, false, true),
			"iceberg":                         getIcebergAttribute(false, false, true),
			"metrics_endpoint":                common.GetMetricsEndpointAttribute(false, false, true),
			"datadog":                         common.GetDatadogAttribute(false, false, true),
			"eks_logging":                     getEksLoggingAttribute(false, false, true),
			"mfa":                             common.GetMFAAttribute(false, false, true),
			"eks_access_entries":              getEksAccessEntriesAttribute(false, false, true),
			"clickhouse_clusters":             getClickHouseClustersAttribute(false, false, true),
			"clickhouse_keepers":              getClickHouseKeepersAttribute(false, false, true),
			"spec_revision":                   common.SpecRevisionAttribute,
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
				"public":   loadBalancerPublicDefaultObject,
				"internal": loadBalancerInternalDefaultObject,
			}),
		},
		Attributes: map[string]rschema.Attribute{
			"public": rschema.SingleNestedAttribute{
				Optional:            true,
				Computed:            true,
				Default:             objectdefault.StaticValue(loadBalancerPublicDefaultObject),
				MarkdownDescription: common.LOAD_BALANCER_PUBLIC_DESCRIPTION,
				Attributes: map[string]rschema.Attribute{
					"enabled":          common.EnabledAttribute,
					"source_ip_ranges": common.SourceIPRangesAttribute,
					"cross_zone":       crossZoneAttribute,
				},
			},
			"internal": rschema.SingleNestedAttribute{
				Optional:            true,
				Computed:            true,
				Default:             objectdefault.StaticValue(loadBalancerInternalDefaultObject),
				MarkdownDescription: common.LOAD_BALANCER_INTERNAL_DESCRIPTION,
				Attributes: map[string]rschema.Attribute{
					"enabled":          common.EnabledAttribute,
					"source_ip_ranges": common.SourceIPRangesAttribute,
					"cross_zone":       crossZoneAttribute,
					"endpoint_service_allowed_principals": rschema.SetAttribute{
						ElementType:         types.StringType,
						Optional:            true,
						MarkdownDescription: common.AWS_LOAD_BALANCER_ENDPOINT_SERVICE_ALLOWED_PRINCIPALS_DESCRIPTION,
						Validators: []validator.Set{
							setvalidator.SizeAtLeast(1),
						},
					},
					"endpoint_service_supported_regions": rschema.SetAttribute{
						ElementType:         types.StringType,
						Optional:            true,
						MarkdownDescription: common.AWS_LOAD_BALANCER_ENDPOINT_SERVICE_SUPPORTED_REGIONS_DESCRIPTION,
						Validators: []validator.Set{
							setvalidator.SizeAtLeast(1),
						},
					},
				},
			},
		},
	}
}

func getAWSAccountIDAttribute(required, optional, computed bool) rschema.StringAttribute {
	return rschema.StringAttribute{
		Optional:            optional,
		Required:            required,
		Computed:            computed,
		MarkdownDescription: common.AWS_ACCOUNT_ID_DESCRIPTION,
		PlanModifiers: []planmodifier.String{
			modifiers.ImmutableString(),
		},
		Validators: []validator.String{
			stringvalidator.RegexMatches(regexp.MustCompile(`^\d{12}$`),
				"must be a 12-digit number"),
		},
	}
}

func getPeeringConnectionsAttribute(required, optional, computed bool) rschema.ListNestedAttribute {
	return rschema.ListNestedAttribute{
		NestedObject:        peeringAttribute,
		Optional:            optional,
		Required:            required,
		Computed:            computed,
		MarkdownDescription: common.PEERING_CONNECTION_DESCRIPTION,
		Validators: []validator.List{
			listvalidator.SizeAtLeast(1),
		},
	}
}

func getExternalBucketsAttribute(required, optional, computed bool) rschema.SetNestedAttribute {
	return rschema.SetNestedAttribute{
		NestedObject:        externalBucketAttribute,
		Optional:            optional,
		Required:            required,
		Computed:            computed,
		MarkdownDescription: common.EXTERNAL_BUCKET_DESCRIPTION,
		Validators: []validator.Set{
			setvalidator.SizeAtLeast(1),
			validators.UniqueExternalBucketNames(),
		},
	}
}

func getTagsAttribute(required, optional, computed bool) rschema.ListNestedAttribute {
	return common.GetTagsAttribute(required, optional, computed, common.AWS_TAGS_DESCRIPTION)
}

func getEndpointsAttribute(required, optional, computed bool) rschema.ListNestedAttribute {
	return rschema.ListNestedAttribute{
		NestedObject:        endpointAttribute,
		Optional:            optional,
		Required:            required,
		Computed:            computed,
		MarkdownDescription: common.ENDPOINT_DESCRIPTION,
		Validators: []validator.List{
			listvalidator.SizeAtLeast(1),
		},
	}
}

func getCloudConnectAttribute(required, optional, computed bool) rschema.BoolAttribute {
	return rschema.BoolAttribute{
		Optional:            optional,
		Required:            required,
		Computed:            computed,
		MarkdownDescription: common.CLOUD_CONNECT_DESCRIPTION,
		Default:             booldefault.StaticBool(true),
		PlanModifiers: []planmodifier.Bool{
			modifiers.ImmutableBool(),
		},
	}
}

func getZonesAttribute(required, optional, computed bool, description string) rschema.ListAttribute {
	zonesAttribute := common.GetZonesAttribute(required, optional, computed, description)
	zonesAttribute.Validators = []validator.List{
		listvalidator.SizeAtLeast(2),
	}

	return zonesAttribute
}

func getNATAttribute(required, optional, computed bool) rschema.BoolAttribute {
	return rschema.BoolAttribute{
		Required:            required,
		Optional:            optional,
		Computed:            computed,
		MarkdownDescription: common.NAT_DESCRIPTION,
		Default:             booldefault.StaticBool(false),
		PlanModifiers: []planmodifier.Bool{
			modifiers.ImmutableBool(),
		},
	}
}

func getPermissionsBoundaryPolicyArnAttribute(required, optional, computed bool) rschema.StringAttribute {
	return rschema.StringAttribute{
		Required: required,
		Optional: optional,
		Computed: computed,
		PlanModifiers: []planmodifier.String{
			modifiers.ImmutableString(),
		},
		MarkdownDescription: common.PERMISSIONS_BOUNDARY_POLICY_ARN_DESCRIPTION,
	}
}

func getKmsKeyArnAttribute(required, optional, computed bool) rschema.StringAttribute {
	return rschema.StringAttribute{
		Required: required,
		Optional: optional,
		Computed: computed,
		PlanModifiers: []planmodifier.String{
			modifiers.ImmutableString(),
		},
		MarkdownDescription: common.KMS_KEY_ARN_DESCRIPTION,
	}
}

func getResourcePrefixAttribute(required, optional, computed bool) rschema.StringAttribute {
	return rschema.StringAttribute{
		Required: required,
		Optional: optional,
		Computed: computed,
		PlanModifiers: []planmodifier.String{
			modifiers.ImmutableString(),
		},
		MarkdownDescription: common.RESOURCE_PREFIX_DESCRIPTION,
	}
}

func getBackupStorageAttribute(required, optional, computed bool) rschema.SingleNestedAttribute {
	return rschema.SingleNestedAttribute{
		Optional:            optional,
		Required:            required,
		Computed:            computed,
		MarkdownDescription: common.AWS_ENV_BACKUPS_DESCRIPTION,
		Attributes: map[string]rschema.Attribute{
			"custom_bucket": rschema.SingleNestedAttribute{
				Optional:            true,
				MarkdownDescription: common.AWS_BACKUPS_CUSTOM_BUCKET_DESCRIPTION,
				Attributes: map[string]rschema.Attribute{
					"name": rschema.StringAttribute{
						Required:            true,
						MarkdownDescription: common.AWS_BACKUPS_BUCKET_DESCRIPTION,
					},
					"region": rschema.StringAttribute{
						Required:            true,
						MarkdownDescription: common.AWS_BACKUPS_REGION_DESCRIPTION,
					},
					"role_arn": rschema.StringAttribute{
						Required:            true,
						MarkdownDescription: common.AWS_BACKUPS_AUTH_DESCRIPTION,
					},
				},
			},
		},
	}
}

var endpointAttribute = rschema.NestedAttributeObject{
	Attributes: map[string]rschema.Attribute{
		"service_name": rschema.StringAttribute{
			Required:            true,
			MarkdownDescription: common.ENDPOINT_SERVICE_NAME_DESCRIPTION,
		},
		"alias": rschema.StringAttribute{
			Required:            true,
			MarkdownDescription: common.ENDPOINT_ALIAS_DESCRIPTION,
		},
		"private_dns": rschema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			MarkdownDescription: common.ENDPOINT_PRIVATE_DNS_DESCRIPTION,
			Default:             booldefault.StaticBool(false),
		},
	},
}

var peeringAttribute = rschema.NestedAttributeObject{
	Attributes: map[string]rschema.Attribute{
		"aws_account_id": rschema.StringAttribute{
			Optional:            true,
			MarkdownDescription: common.AWS_ACCOUNT_ID_DESCRIPTION,
		},
		"vpc_id": rschema.StringAttribute{
			Required:            true,
			MarkdownDescription: common.PEERING_CONNECTION_VPC_ID_DESCRIPTION,
		},
		"vpc_region": rschema.StringAttribute{
			Optional:            true,
			MarkdownDescription: common.PEERING_CONNECTION_VPC_REGION_DESCRIPTION,
		},
	},
}

var externalBucketAttribute = rschema.NestedAttributeObject{
	Attributes: map[string]rschema.Attribute{
		"name": rschema.StringAttribute{
			Required:            true,
			MarkdownDescription: common.EXTERNAL_BUCKET_NAME_DESCRIPTION,
		},
		"kms_key_arn": rschema.StringAttribute{
			Optional:            true,
			MarkdownDescription: common.EXTERNAL_BUCKET_KMS_KEY_ARN_DESCRIPTION,
		},
	},
}

var crossZoneAttribute = rschema.BoolAttribute{
	Optional:            true,
	Computed:            true,
	MarkdownDescription: common.AWS_LOAD_BALANCER_CROSS_ZONE_DESCRIPTION,
	Default:             booldefault.StaticBool(false),
}

var loadBalancerInternalDefaultObject, _ = types.ObjectValue(
	map[string]attr.Type{
		"enabled":    types.BoolType,
		"cross_zone": types.BoolType,
		"source_ip_ranges": types.ListType{
			ElemType: types.StringType,
		},
		"endpoint_service_allowed_principals": types.SetType{
			ElemType: types.StringType,
		},
		"endpoint_service_supported_regions": types.SetType{
			ElemType: types.StringType,
		},
	},
	map[string]attr.Value{
		"enabled":                             types.BoolValue(false),
		"cross_zone":                          types.BoolValue(false),
		"source_ip_ranges":                    types.ListNull(types.StringType),
		"endpoint_service_allowed_principals": types.SetNull(types.StringType),
		"endpoint_service_supported_regions":  types.SetNull(types.StringType),
	},
)

var loadBalancerPublicDefaultObject, _ = types.ObjectValue(
	map[string]attr.Type{
		"enabled":    types.BoolType,
		"cross_zone": types.BoolType,
		"source_ip_ranges": types.ListType{
			ElemType: types.StringType,
		},
	},
	map[string]attr.Value{
		"enabled":          types.BoolValue(false),
		"cross_zone":       types.BoolValue(false),
		"source_ip_ranges": types.ListNull(types.StringType),
	},
)

var maintenanceDefaultObject, _ = types.ObjectValue(
	map[string]attr.Type{
		"enabled": types.BoolType,
	},
	map[string]attr.Value{
		"enabled": types.BoolValue(true),
	},
)

func getIcebergAttribute(required, optional, computed bool) rschema.SingleNestedAttribute {
	return rschema.SingleNestedAttribute{
		Optional:            optional,
		Required:            required,
		Computed:            computed,
		MarkdownDescription: common.ICEBERG_DESCRIPTION,
		Attributes: map[string]rschema.Attribute{
			"catalogs": rschema.ListNestedAttribute{
				Required:            true,
				MarkdownDescription: common.ICEBERG_CATALOGS_DESCRIPTION,
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
				},
				NestedObject: rschema.NestedAttributeObject{
					Attributes: map[string]rschema.Attribute{
						"name": rschema.StringAttribute{
							Optional:            true,
							MarkdownDescription: common.ICEBERG_CATALOG_NAME_DESCRIPTION,
						},
						"type": rschema.StringAttribute{
							Required:            true,
							MarkdownDescription: common.ICEBERG_CATALOG_TYPE_DESCRIPTION,
							Validators: []validator.String{
								stringvalidator.OneOf(
									"S3",
									"S3_TABLE",
								),
							},
						},
						"custom_s3_bucket": rschema.StringAttribute{
							Optional:            true,
							MarkdownDescription: common.ICEBERG_CATALOG_CUSTOM_S3_BUCKET_DESCRIPTION,
						},
						"custom_s3_bucket_path": rschema.StringAttribute{
							Optional:            true,
							MarkdownDescription: common.ICEBERG_CATALOG_CUSTOM_S3_BUCKET_PATH_DESCRIPTION,
						},
						"custom_s3_table_bucket_arn": rschema.StringAttribute{
							Optional:            true,
							MarkdownDescription: common.ICEBERG_CATALOG_CUSTOM_S3_TABLE_BUCKET_ARN_DESCRIPTION,
						},
						"anonymous_access_enabled": rschema.BoolAttribute{
							Optional:            true,
							Computed:            true,
							MarkdownDescription: common.ICEBERG_CATALOG_ANONYMOUS_ACCESS_ENABLED_DESCRIPTION,
							Default:             booldefault.StaticBool(false),
						},
						"maintenance": rschema.SingleNestedAttribute{
							Optional:            true,
							Computed:            true,
							Default:             objectdefault.StaticValue(maintenanceDefaultObject),
							MarkdownDescription: common.ICEBERG_CATALOG_MAINTENANCE_DESCRIPTION,
							Attributes: map[string]rschema.Attribute{
								"enabled": rschema.BoolAttribute{
									Optional:            true,
									Computed:            true,
									MarkdownDescription: common.ICEBERG_CATALOG_MAINTENANCE_ENABLED_DESCRIPTION,
									Default:             booldefault.StaticBool(true),
								},
							},
						},
						"watches": rschema.ListNestedAttribute{
							Optional:            true,
							MarkdownDescription: common.ICEBERG_CATALOG_WATCHES_DESCRIPTION,
							NestedObject: rschema.NestedAttributeObject{
								Attributes: map[string]rschema.Attribute{
									"table": rschema.StringAttribute{
										Required:            true,
										MarkdownDescription: common.ICEBERG_CATALOG_WATCH_TABLE_DESCRIPTION,
									},
									"paths_relative_to_table_location": rschema.ListAttribute{
										ElementType:         types.StringType,
										Optional:            true,
										MarkdownDescription: common.ICEBERG_CATALOG_WATCH_PATHS_DESCRIPTION,
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func getEksAccessEntriesAttribute(required, optional, computed bool) rschema.SetNestedAttribute {
	return rschema.SetNestedAttribute{
		NestedObject:        eksAccessEntryAttribute,
		Optional:            optional,
		Required:            required,
		Computed:            computed,
		MarkdownDescription: common.EKS_ACCESS_ENTRIES_DESCRIPTION,
		Validators: []validator.Set{
			setvalidator.SizeAtLeast(1),
			setvalidator.SizeAtMost(8),
			validators.UniqueEKSAccessEntryPrincipals(),
		},
	}
}

var eksAccessEntryAttribute = rschema.NestedAttributeObject{
	Attributes: map[string]rschema.Attribute{
		"principal_arn": rschema.StringAttribute{
			Required:            true,
			MarkdownDescription: common.EKS_ACCESS_ENTRY_PRINCIPAL_ARN_DESCRIPTION,
			Validators: []validator.String{
				stringvalidator.RegexMatches(regexp.MustCompile(`^arn:aws[a-zA-Z-]*:iam::\d{12}:(role|user)/.+$`),
					"must be an IAM role or user ARN (arn:aws:iam::123456789012:role/name)"),
			},
		},
		"access_level": rschema.StringAttribute{
			Required:            true,
			MarkdownDescription: common.EKS_ACCESS_ENTRY_ACCESS_LEVEL_DESCRIPTION,
			Validators: []validator.String{
				stringvalidator.OneOf(
					string(sdk.AWSEnvEKSAccessLevelAdmin),
					string(sdk.AWSEnvEKSAccessLevelReadWrite),
					string(sdk.AWSEnvEKSAccessLevelReadOnly),
				),
			},
		},
	},
}

func getEksLoggingAttribute(required, optional, computed bool) rschema.BoolAttribute {
	return rschema.BoolAttribute{
		Optional:            optional,
		Required:            required,
		Computed:            computed,
		MarkdownDescription: common.EKS_LOGGING_DESCRIPTION,
		Default:             booldefault.StaticBool(false),
	}
}

func getClickHouseClustersAttribute(required, optional, computed bool) rschema.MapNestedAttribute {
	performance := common.GetClickHouseDiskPerformanceAttributes()
	return common.GetClickHouseClustersAttribute(required, optional, computed, map[string]rschema.Attribute{
		"disk":        common.GetClickHouseDiskAttribute(performance),
		"extra_disks": common.GetClickHouseExtraDisksAttribute(performance),
		"backup":      common.GetClickHouseBackupAttribute(common.AWS_CLICKHOUSE_CLUSTER_BACKUP_DESCRIPTION),
		"connection":  common.GetClickHouseConnectionAttribute(common.AWS_CLICKHOUSE_CLUSTER_SOURCE_IP_RANGES_DESCRIPTION, common.AWS_CLICKHOUSE_CLUSTER_PUBLIC_ENDPOINT_DESCRIPTION),
	})
}

func getClickHouseKeepersAttribute(required, optional, computed bool) rschema.MapNestedAttribute {
	return common.GetClickHouseKeepersAttribute(required, optional, computed, map[string]rschema.Attribute{
		"disk": common.GetClickHouseDiskAttribute(common.GetClickHouseDiskPerformanceAttributes()),
	})
}
