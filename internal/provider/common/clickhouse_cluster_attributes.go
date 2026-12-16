package common

import (
	"maps"
	"regexp"

	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/modifiers"
	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/validators"
	"github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Platform users: the API refuses and hides all but datadog, which the Datadog agent creates in ClickHouse directly.
var ReservedClickHouseUsers = []string{"grafana", "datadog", "default", "clickhouse_operator", "swarm_access", "altinity_cloud_backup"}

var clickHouseNameRegex = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,13}[a-z0-9]$")

var clickHouseNameValidator = stringvalidator.RegexMatches(clickHouseNameRegex, "must be 2-15 lowercase alphanumerics or hyphens, starting and ending with an alphanumeric")

// Every env declares the same password enum; the AWS one stands in for all of them.
var clickHousePasswordTypes = []string{
	string(client.AWSEnvClickHouseUserPasswordTypeSha256Hex),
	string(client.AWSEnvClickHouseUserPasswordTypeDoubleSha1Hex),
}

var clickHouseExtraDiskNameRegex = regexp.MustCompile("^disk")

// envAttributes holds what differs per cloud, such as `disk` and `extra_disks`; an entry replaces the default of the same name.
func GetClickHouseClustersAttribute(required, optional, computed bool, envAttributes map[string]rschema.Attribute) rschema.MapNestedAttribute {
	description := CLICKHOUSE_CLUSTERS_DESCRIPTION
	if computed {
		description = CLICKHOUSE_CLUSTERS_DATA_SOURCE_DESCRIPTION
	}

	attributes := map[string]rschema.Attribute{
		"node_type": getClickHouseNodeTypeAttribute(CLICKHOUSE_CLUSTER_NODE_TYPE_DESCRIPTION),
		"image":     GetClickHouseImageAttribute(CLICKHOUSE_CLUSTER_IMAGE_DESCRIPTION),
		"zones":     GetClickHouseZonesAttribute(CLICKHOUSE_CLUSTER_ZONES_DESCRIPTION),
		"shards": rschema.Int64Attribute{
			Optional:            true,
			Computed:            true,
			Default:             int64default.StaticInt64(1),
			MarkdownDescription: CLICKHOUSE_CLUSTER_SHARDS_DESCRIPTION,
			Validators: []validator.Int64{
				int64validator.AtLeast(1),
			},
		},
		"replicas": rschema.Int64Attribute{
			Optional:            true,
			Computed:            true,
			Default:             int64default.StaticInt64(1),
			MarkdownDescription: CLICKHOUSE_CLUSTER_REPLICAS_DESCRIPTION,
			Validators: []validator.Int64{
				int64validator.AtLeast(1),
			},
		},
		"stopped": rschema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(false),
			MarkdownDescription: CLICKHOUSE_CLUSTER_STOPPED_DESCRIPTION,
		},
		"keeper": rschema.StringAttribute{
			Optional:            true,
			MarkdownDescription: CLICKHOUSE_CLUSTER_KEEPER_DESCRIPTION,
			Validators: []validator.String{
				stringvalidator.LengthAtLeast(1),
			},
		},
		"users":           getClickHouseUsersAttribute(computed),
		"profiles":        getClickHouseProfilesAttribute(),
		"quotas":          GetClickHouseQuotasAttribute(),
		"server_settings": getClickHouseSettingsAttribute(CLICKHOUSE_CLUSTER_SERVER_SETTINGS_DESCRIPTION),
		"backup":          GetClickHouseBackupAttribute(CLICKHOUSE_CLUSTER_BACKUP_DESCRIPTION),
	}
	maps.Copy(attributes, envAttributes)

	return rschema.MapNestedAttribute{
		Required:            required,
		Optional:            optional,
		Computed:            computed,
		MarkdownDescription: description,
		Validators: []validator.Map{
			mapvalidator.KeysAre(clickHouseNameValidator),
		},
		NestedObject: rschema.NestedAttributeObject{Attributes: attributes},
	}
}

func GetClickHouseKeepersAttribute(required, optional, computed bool, envAttributes map[string]rschema.Attribute) rschema.MapNestedAttribute {
	description := CLICKHOUSE_KEEPERS_DESCRIPTION
	if computed {
		description = CLICKHOUSE_KEEPERS_DATA_SOURCE_DESCRIPTION
	}

	attributes := map[string]rschema.Attribute{
		"node_type": getClickHouseNodeTypeAttribute(CLICKHOUSE_KEEPER_NODE_TYPE_DESCRIPTION),
		"zones":     GetClickHouseZonesAttribute(CLICKHOUSE_KEEPER_ZONES_DESCRIPTION),
		"replicas": rschema.Int64Attribute{
			Optional:            true,
			Computed:            true,
			Default:             int64default.StaticInt64(1),
			MarkdownDescription: CLICKHOUSE_KEEPER_REPLICAS_DESCRIPTION,
			Validators: []validator.Int64{
				int64validator.OneOf(1, 3),
			},
		},
		"stopped": rschema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(false),
			MarkdownDescription: CLICKHOUSE_KEEPER_STOPPED_DESCRIPTION,
		},
	}
	maps.Copy(attributes, envAttributes)

	return rschema.MapNestedAttribute{
		Required:            required,
		Optional:            optional,
		Computed:            computed,
		MarkdownDescription: description,
		Validators: []validator.Map{
			mapvalidator.KeysAre(clickHouseNameValidator),
		},
		NestedObject: rschema.NestedAttributeObject{Attributes: attributes},
	}
}

// No default: the API picks one per environment, and leaving it out of an update keeps the current value.
func GetClickHouseBackupAttribute(description string) rschema.SingleNestedAttribute {
	return rschema.SingleNestedAttribute{
		Optional:            true,
		Computed:            true,
		MarkdownDescription: description,
		PlanModifiers: []planmodifier.Object{
			objectplanmodifier.UseNonNullStateForUnknown(),
			modifiers.UnknownFieldsObject(),
		},
		Attributes: map[string]rschema.Attribute{
			"enabled": rschema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseNonNullStateForUnknown()},
				MarkdownDescription: CLICKHOUSE_CLUSTER_BACKUP_ENABLED_DESCRIPTION,
			},
		},
	}
}

func GetClickHouseConnectionAttribute(sourceIPRangesDescription, publicEndpointDescription string) rschema.SingleNestedAttribute {
	return rschema.SingleNestedAttribute{
		Optional:            true,
		Computed:            true,
		Default:             objectdefault.StaticValue(clickHouseConnectionDefault),
		MarkdownDescription: CLICKHOUSE_CLUSTER_CONNECTION_DESCRIPTION,
		Attributes: map[string]rschema.Attribute{
			"source_ip_ranges": rschema.SetAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				Default:             setdefault.StaticValue(emptyStringSet),
				MarkdownDescription: sourceIPRangesDescription,
				Validators: []validator.Set{
					setvalidator.NoNullValues(),
					setvalidator.ValueStringsAre(validators.IPv4AddressOrCIDR()),
				},
			},
			"public_endpoint_enabled": rschema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: publicEndpointDescription,
			},
			"zone_awareness_enabled": rschema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: CLICKHOUSE_CLUSTER_ZONE_AWARENESS_DESCRIPTION,
			},
		},
	}
}

var emptyStringSet = types.SetValueMust(types.StringType, []attr.Value{})

var clickHouseConnectionDefault = types.ObjectValueMust(
	map[string]attr.Type{
		"source_ip_ranges":        types.SetType{ElemType: types.StringType},
		"public_endpoint_enabled": types.BoolType,
		"zone_awareness_enabled":  types.BoolType,
	},
	map[string]attr.Value{
		"source_ip_ranges":        emptyStringSet,
		"public_endpoint_enabled": types.BoolValue(true),
		"zone_awareness_enabled":  types.BoolValue(true),
	},
)

func GetClickHouseImageAttribute(description string) rschema.StringAttribute {
	return rschema.StringAttribute{
		Optional:            true,
		Computed:            true,
		PlanModifiers:       []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
		MarkdownDescription: description,
		Validators: []validator.String{
			stringvalidator.LengthAtLeast(1),
		},
	}
}

func GetClickHouseZonesAttribute(description string) rschema.ListAttribute {
	return rschema.ListAttribute{
		ElementType:         types.StringType,
		Optional:            true,
		Computed:            true,
		PlanModifiers:       []planmodifier.List{listplanmodifier.UseNonNullStateForUnknown()},
		MarkdownDescription: description,
		Validators: []validator.List{
			listvalidator.SizeAtLeast(1),
			listvalidator.UniqueValues(),
		},
	}
}

func getClickHouseNodeTypeAttribute(description string) rschema.StringAttribute {
	return rschema.StringAttribute{
		Required:            true,
		MarkdownDescription: description,
		Validators: []validator.String{
			stringvalidator.LengthAtLeast(1),
		},
	}
}

// tuning adds the per-cloud volume knobs next to `size_in_gib`; nil where the cloud has none.
func GetClickHouseDiskAttribute(tuning map[string]rschema.Attribute) rschema.SingleNestedAttribute {
	return rschema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: CLICKHOUSE_DISK_DESCRIPTION,
		Attributes:          clickHouseDiskAttributes(tuning),
	}
}

func GetClickHouseExtraDisksAttribute(tuning map[string]rschema.Attribute) rschema.MapNestedAttribute {
	return rschema.MapNestedAttribute{
		Optional:            true,
		MarkdownDescription: CLICKHOUSE_EXTRA_DISKS_DESCRIPTION,
		Validators: []validator.Map{
			mapvalidator.SizeAtMost(8),
			mapvalidator.KeysAre(
				stringvalidator.LengthBetween(1, 16),
				stringvalidator.RegexMatches(clickHouseExtraDiskNameRegex, "must start with `disk`"),
			),
		},
		NestedObject: rschema.NestedAttributeObject{Attributes: clickHouseDiskAttributes(tuning)},
	}
}

func clickHouseDiskAttributes(tuning map[string]rschema.Attribute) map[string]rschema.Attribute {
	attributes := map[string]rschema.Attribute{
		"size_in_gib": rschema.Int64Attribute{
			Required:            true,
			MarkdownDescription: CLICKHOUSE_DISK_SIZE_DESCRIPTION,
			Validators: []validator.Int64{
				int64validator.AtLeast(1),
			},
		},
	}
	maps.Copy(attributes, tuning)
	return attributes
}

func GetClickHouseDiskPerformanceAttributes() map[string]rschema.Attribute {
	return map[string]rschema.Attribute{
		"iops": rschema.Int64Attribute{
			Optional:            true,
			MarkdownDescription: CLICKHOUSE_DISK_IOPS_DESCRIPTION,
			Validators: []validator.Int64{
				int64validator.AtLeast(1),
			},
		},
		"throughput_in_mibps": rschema.Int64Attribute{
			Optional:            true,
			MarkdownDescription: CLICKHOUSE_DISK_THROUGHPUT_DESCRIPTION,
			Validators: []validator.Int64{
				int64validator.AtLeast(1),
			},
		},
	}
}

func getClickHouseSettingsAttribute(description string) rschema.MapAttribute {
	return rschema.MapAttribute{
		ElementType:         types.StringType,
		Optional:            true,
		MarkdownDescription: description,
		Validators: []validator.Map{
			mapvalidator.KeysAre(stringvalidator.LengthAtLeast(1)),
			mapvalidator.NoNullValues(),
		},
	}
}

func getClickHouseProfilesAttribute() rschema.MapNestedAttribute {
	return rschema.MapNestedAttribute{
		Optional:            true,
		MarkdownDescription: CLICKHOUSE_PROFILES_DESCRIPTION,
		Validators: []validator.Map{
			mapvalidator.KeysAre(stringvalidator.LengthAtLeast(1)),
		},
		NestedObject: rschema.NestedAttributeObject{
			Attributes: map[string]rschema.Attribute{
				"settings": getClickHouseSettingsAttribute(CLICKHOUSE_PROFILE_SETTINGS_DESCRIPTION),
			},
		},
	}
}

// The API has no field for the digest, so marking the data source's always-null enc_value sensitive would only taint users.
func getClickHouseUsersAttribute(dataSource bool) rschema.MapNestedAttribute {
	description, encValueDescription := CLICKHOUSE_USERS_DESCRIPTION, CLICKHOUSE_USER_PASSWORD_ENC_VALUE_DESCRIPTION
	if dataSource {
		description, encValueDescription = CLICKHOUSE_USERS_DATA_SOURCE_DESCRIPTION, CLICKHOUSE_USER_PASSWORD_ENC_VALUE_DATA_SOURCE_DESCRIPTION
	}

	return rschema.MapNestedAttribute{
		Optional:            true,
		MarkdownDescription: description,
		Validators: []validator.Map{
			mapvalidator.KeysAre(
				stringvalidator.LengthAtLeast(1),
				stringvalidator.NoneOf(ReservedClickHouseUsers...),
			),
		},
		NestedObject: rschema.NestedAttributeObject{
			Attributes: map[string]rschema.Attribute{
				"profile": rschema.StringAttribute{
					Optional:            true,
					MarkdownDescription: CLICKHOUSE_USER_PROFILE_DESCRIPTION,
					Validators: []validator.String{
						stringvalidator.LengthAtLeast(1),
					},
				},
				"quota": rschema.StringAttribute{
					Optional:            true,
					MarkdownDescription: CLICKHOUSE_USER_QUOTA_DESCRIPTION,
					Validators: []validator.String{
						stringvalidator.LengthAtLeast(1),
					},
				},
				"access_management": rschema.BoolAttribute{
					Optional:            true,
					Computed:            true,
					Default:             booldefault.StaticBool(false),
					MarkdownDescription: CLICKHOUSE_USER_ACCESS_MANAGEMENT_DESCRIPTION,
				},
				"named_collection_control": rschema.BoolAttribute{
					Optional:            true,
					Computed:            true,
					Default:             booldefault.StaticBool(false),
					MarkdownDescription: CLICKHOUSE_USER_NAMED_COLLECTION_CONTROL_DESCRIPTION,
				},
				"show_named_collections_secrets": rschema.BoolAttribute{
					Optional:            true,
					Computed:            true,
					Default:             booldefault.StaticBool(false),
					MarkdownDescription: CLICKHOUSE_USER_SHOW_NAMED_COLLECTIONS_SECRETS_DESCRIPTION,
				},
				"databases": rschema.ListAttribute{
					ElementType:         types.StringType,
					Optional:            true,
					MarkdownDescription: CLICKHOUSE_USER_DATABASES_DESCRIPTION,
					Validators: []validator.List{
						listvalidator.SizeAtLeast(1),
						listvalidator.UniqueValues(),
					},
				},
				"grants": rschema.ListAttribute{
					ElementType:         types.StringType,
					Optional:            true,
					MarkdownDescription: CLICKHOUSE_USER_GRANTS_DESCRIPTION,
					Validators: []validator.List{
						listvalidator.UniqueValues(),
						listvalidator.ConflictsWith(
							path.MatchRelative().AtParent().AtName("databases"),
							path.MatchRelative().AtParent().AtName("access_management"),
							path.MatchRelative().AtParent().AtName("named_collection_control"),
							path.MatchRelative().AtParent().AtName("show_named_collections_secrets"),
						),
					},
				},
				"password": rschema.SingleNestedAttribute{
					Required:            true,
					MarkdownDescription: CLICKHOUSE_USER_PASSWORD_DESCRIPTION,
					Attributes: map[string]rschema.Attribute{
						"type": rschema.StringAttribute{
							Required:            true,
							MarkdownDescription: CLICKHOUSE_USER_PASSWORD_TYPE_DESCRIPTION,
							Validators: []validator.String{
								stringvalidator.OneOf(clickHousePasswordTypes...),
							},
						},
						"enc_value": rschema.StringAttribute{
							Optional:            true,
							Sensitive:           !dataSource,
							MarkdownDescription: encValueDescription,
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
							},
						},
					},
				},
			},
		},
	}
}
