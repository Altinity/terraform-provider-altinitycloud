package env

import (
	"fmt"
	"regexp"

	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/common"
	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/modifiers"
	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/validators"
	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Platform-injected: the API rejects them on input and can return them in a read.
var reservedClickHouseUsers = []string{"grafana", "datadog", "default", "clickhouse_operator", "swarm_access"}

var clickHouseNameRegex = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,13}[a-z0-9]$")

var clickHouseNameValidator = stringvalidator.RegexMatches(clickHouseNameRegex, "must be 2-15 lowercase alphanumerics or hyphens, starting and ending with an alphanumeric")

var clickHousePasswordTypes = []string{
	string(sdk.AWSEnvClickHouseUserPasswordTypeSha256Hex),
	string(sdk.AWSEnvClickHouseUserPasswordTypeDoubleSha1Hex),
}

// The API upserts by name, so a repeated name would silently keep only the last entry.
func uniqueClickHouseNames(attribute, entry string) validator.List {
	return validators.UniqueListObjectAttribute(attribute, fmt.Sprintf("Duplicate ClickHouse %s", entry),
		func(value string) string {
			return fmt.Sprintf("More than one %s is named %q. Names must be unique within the list.", entry, value)
		})
}

var clickHouseExtraDiskNameRegex = regexp.MustCompile("^disk")

func getClickHouseClustersAttribute(required, optional, computed bool) rschema.MapNestedAttribute {
	description := common.CLICKHOUSE_CLUSTERS_DESCRIPTION
	if computed {
		description = common.CLICKHOUSE_CLUSTERS_DATA_SOURCE_DESCRIPTION
	}

	return rschema.MapNestedAttribute{
		Required:            required,
		Optional:            optional,
		Computed:            computed,
		MarkdownDescription: description,
		Validators: []validator.Map{
			mapvalidator.SizeAtLeast(1),
			mapvalidator.KeysAre(clickHouseNameValidator),
		},
		NestedObject: rschema.NestedAttributeObject{
			Attributes: map[string]rschema.Attribute{
				"image": rschema.StringAttribute{
					Optional:            true,
					Computed:            true,
					PlanModifiers:       []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
					MarkdownDescription: common.CLICKHOUSE_CLUSTER_IMAGE_DESCRIPTION,
					Validators: []validator.String{
						stringvalidator.LengthAtLeast(1),
					},
				},
				"instance_type": rschema.StringAttribute{
					Required:            true,
					MarkdownDescription: common.CLICKHOUSE_CLUSTER_INSTANCE_TYPE_DESCRIPTION,
					Validators: []validator.String{
						stringvalidator.LengthAtLeast(1),
					},
				},
				"zones": rschema.ListAttribute{
					ElementType:         types.StringType,
					Optional:            true,
					Computed:            true,
					PlanModifiers:       []planmodifier.List{listplanmodifier.UseNonNullStateForUnknown()},
					MarkdownDescription: common.CLICKHOUSE_CLUSTER_ZONES_DESCRIPTION,
					Validators: []validator.List{
						listvalidator.SizeAtLeast(1),
						listvalidator.UniqueValues(),
					},
				},
				"shards": rschema.Int64Attribute{
					Optional:            true,
					Computed:            true,
					Default:             int64default.StaticInt64(1),
					MarkdownDescription: common.CLICKHOUSE_CLUSTER_SHARDS_DESCRIPTION,
					Validators: []validator.Int64{
						int64validator.AtLeast(1),
					},
				},
				"replicas": rschema.Int64Attribute{
					Optional:            true,
					Computed:            true,
					Default:             int64default.StaticInt64(1),
					MarkdownDescription: common.CLICKHOUSE_CLUSTER_REPLICAS_DESCRIPTION,
					Validators: []validator.Int64{
						int64validator.AtLeast(1),
					},
				},
				"stopped": rschema.BoolAttribute{
					Optional:            true,
					Computed:            true,
					Default:             booldefault.StaticBool(false),
					MarkdownDescription: common.CLICKHOUSE_CLUSTER_STOPPED_DESCRIPTION,
				},
				"keeper": rschema.StringAttribute{
					Optional:            true,
					MarkdownDescription: common.CLICKHOUSE_CLUSTER_KEEPER_DESCRIPTION,
					Validators: []validator.String{
						stringvalidator.LengthAtLeast(1),
					},
				},
				"disk":            getClickHouseDiskAttribute(),
				"extra_disks":     getClickHouseExtraDisksAttribute(),
				"users":           getClickHouseUsersAttribute(computed),
				"profiles":        getClickHouseProfilesAttribute(),
				"quotas":          common.GetClickHouseQuotasAttribute(),
				"server_settings": getClickHouseSettingsAttribute(common.CLICKHOUSE_CLUSTER_SERVER_SETTINGS_DESCRIPTION),
				"backup":          getClickHouseBackupAttribute(),
			},
		},
	}
}

// No Default: the server picks it per env, and omitting backup on input keeps the stored value.
func getClickHouseBackupAttribute() rschema.SingleNestedAttribute {
	return rschema.SingleNestedAttribute{
		Optional:            true,
		Computed:            true,
		MarkdownDescription: common.CLICKHOUSE_CLUSTER_BACKUP_DESCRIPTION,
		PlanModifiers: []planmodifier.Object{
			objectplanmodifier.UseNonNullStateForUnknown(),
			modifiers.UnknownFieldsObject(),
		},
		Attributes: map[string]rschema.Attribute{
			"enabled": rschema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseNonNullStateForUnknown()},
				MarkdownDescription: common.CLICKHOUSE_CLUSTER_BACKUP_ENABLED_DESCRIPTION,
			},
		},
	}
}

func getClickHouseKeepersAttribute(required, optional, computed bool) rschema.MapNestedAttribute {
	description := common.CLICKHOUSE_KEEPERS_DESCRIPTION
	if computed {
		description = common.CLICKHOUSE_KEEPERS_DATA_SOURCE_DESCRIPTION
	}

	return rschema.MapNestedAttribute{
		Required:            required,
		Optional:            optional,
		Computed:            computed,
		MarkdownDescription: description,
		Validators: []validator.Map{
			mapvalidator.SizeAtLeast(1),
			mapvalidator.KeysAre(clickHouseNameValidator),
		},
		NestedObject: rschema.NestedAttributeObject{
			Attributes: map[string]rschema.Attribute{
				"instance_type": rschema.StringAttribute{
					Required:            true,
					MarkdownDescription: common.CLICKHOUSE_KEEPER_INSTANCE_TYPE_DESCRIPTION,
					Validators: []validator.String{
						stringvalidator.LengthAtLeast(1),
					},
				},
				"zones": rschema.ListAttribute{
					ElementType:         types.StringType,
					Optional:            true,
					Computed:            true,
					PlanModifiers:       []planmodifier.List{listplanmodifier.UseNonNullStateForUnknown()},
					MarkdownDescription: common.CLICKHOUSE_KEEPER_ZONES_DESCRIPTION,
					Validators: []validator.List{
						listvalidator.SizeAtLeast(1),
						listvalidator.UniqueValues(),
					},
				},
				"replicas": rschema.Int64Attribute{
					Optional:            true,
					Computed:            true,
					Default:             int64default.StaticInt64(1),
					MarkdownDescription: common.CLICKHOUSE_KEEPER_REPLICAS_DESCRIPTION,
					Validators: []validator.Int64{
						int64validator.OneOf(1, 3),
					},
				},
				"stopped": rschema.BoolAttribute{
					Optional:            true,
					Computed:            true,
					Default:             booldefault.StaticBool(false),
					MarkdownDescription: common.CLICKHOUSE_KEEPER_STOPPED_DESCRIPTION,
				},
				"disk": getClickHouseDiskAttribute(),
			},
		},
	}
}

func getClickHouseDiskAttribute() rschema.SingleNestedAttribute {
	return rschema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: common.CLICKHOUSE_DISK_DESCRIPTION,
		Attributes: map[string]rschema.Attribute{
			"size_in_gib":         getClickHouseDiskSizeAttribute(),
			"iops":                getClickHouseDiskIopsAttribute(),
			"throughput_in_mibps": getClickHouseDiskThroughputAttribute(),
		},
	}
}

func getClickHouseExtraDisksAttribute() rschema.MapNestedAttribute {
	return rschema.MapNestedAttribute{
		Optional:            true,
		MarkdownDescription: common.CLICKHOUSE_EXTRA_DISKS_DESCRIPTION,
		Validators: []validator.Map{
			mapvalidator.SizeAtMost(8),
			mapvalidator.KeysAre(
				stringvalidator.LengthBetween(1, 16),
				stringvalidator.RegexMatches(clickHouseExtraDiskNameRegex, "must start with `disk`"),
			),
		},
		NestedObject: rschema.NestedAttributeObject{
			Attributes: map[string]rschema.Attribute{
				"size_in_gib":         getClickHouseDiskSizeAttribute(),
				"iops":                getClickHouseDiskIopsAttribute(),
				"throughput_in_mibps": getClickHouseDiskThroughputAttribute(),
			},
		},
	}
}

func getClickHouseDiskSizeAttribute() rschema.Int64Attribute {
	return rschema.Int64Attribute{
		Required:            true,
		MarkdownDescription: common.CLICKHOUSE_DISK_SIZE_DESCRIPTION,
		Validators: []validator.Int64{
			int64validator.AtLeast(1),
		},
	}
}

func getClickHouseDiskIopsAttribute() rschema.Int64Attribute {
	return rschema.Int64Attribute{
		Optional:            true,
		MarkdownDescription: common.CLICKHOUSE_DISK_IOPS_DESCRIPTION,
		Validators: []validator.Int64{
			int64validator.AtLeast(1),
		},
	}
}

func getClickHouseDiskThroughputAttribute() rschema.Int64Attribute {
	return rschema.Int64Attribute{
		Optional:            true,
		MarkdownDescription: common.CLICKHOUSE_DISK_THROUGHPUT_DESCRIPTION,
		Validators: []validator.Int64{
			int64validator.AtLeast(1),
		},
	}
}

func getClickHouseSettingsAttribute(description string) rschema.ListNestedAttribute {
	return rschema.ListNestedAttribute{
		Optional:            true,
		MarkdownDescription: description,
		Validators: []validator.List{
			uniqueClickHouseNames("key", "setting"),
		},
		NestedObject: rschema.NestedAttributeObject{
			Attributes: map[string]rschema.Attribute{
				"key": rschema.StringAttribute{
					Required:            true,
					MarkdownDescription: common.CLICKHOUSE_SETTING_KEY_DESCRIPTION,
					Validators: []validator.String{
						stringvalidator.LengthAtLeast(1),
					},
				},
				"value": rschema.StringAttribute{
					Required:            true,
					MarkdownDescription: common.CLICKHOUSE_SETTING_VALUE_DESCRIPTION,
				},
			},
		},
	}
}

func getClickHouseProfilesAttribute() rschema.MapNestedAttribute {
	return rschema.MapNestedAttribute{
		Optional:            true,
		MarkdownDescription: common.CLICKHOUSE_PROFILES_DESCRIPTION,
		Validators: []validator.Map{
			mapvalidator.KeysAre(stringvalidator.LengthAtLeast(1)),
		},
		NestedObject: rschema.NestedAttributeObject{
			Attributes: map[string]rschema.Attribute{
				"settings": getClickHouseSettingsAttribute(common.CLICKHOUSE_PROFILE_SETTINGS_DESCRIPTION),
			},
		},
	}
}

// The API has no field for the digest, so marking the data source's always-null enc_value sensitive would only taint users.
func getClickHouseUsersAttribute(dataSource bool) rschema.MapNestedAttribute {
	description, encValueDescription := common.CLICKHOUSE_USERS_DESCRIPTION, common.CLICKHOUSE_USER_PASSWORD_ENC_VALUE_DESCRIPTION
	if dataSource {
		description, encValueDescription = common.CLICKHOUSE_USERS_DATA_SOURCE_DESCRIPTION, common.CLICKHOUSE_USER_PASSWORD_ENC_VALUE_DATA_SOURCE_DESCRIPTION
	}

	return rschema.MapNestedAttribute{
		Optional:            true,
		MarkdownDescription: description,
		Validators: []validator.Map{
			mapvalidator.KeysAre(
				stringvalidator.LengthAtLeast(1),
				stringvalidator.NoneOf(reservedClickHouseUsers...),
			),
		},
		NestedObject: rschema.NestedAttributeObject{
			Attributes: map[string]rschema.Attribute{
				"profile": rschema.StringAttribute{
					Optional:            true,
					MarkdownDescription: common.CLICKHOUSE_USER_PROFILE_DESCRIPTION,
					Validators: []validator.String{
						stringvalidator.LengthAtLeast(1),
					},
				},
				"quota": rschema.StringAttribute{
					Optional:            true,
					MarkdownDescription: common.CLICKHOUSE_USER_QUOTA_DESCRIPTION,
					Validators: []validator.String{
						stringvalidator.LengthAtLeast(1),
					},
				},
				"networks": rschema.SingleNestedAttribute{
					Optional:            true,
					MarkdownDescription: common.CLICKHOUSE_USER_NETWORKS_DESCRIPTION,
					Attributes: map[string]rschema.Attribute{
						"ips": rschema.ListAttribute{
							ElementType:         types.StringType,
							Optional:            true,
							MarkdownDescription: common.CLICKHOUSE_USER_NETWORKS_IPS_DESCRIPTION,
							Validators: []validator.List{
								listvalidator.SizeAtLeast(1),
								listvalidator.UniqueValues(),
							},
						},
					},
				},
				"access_management": rschema.BoolAttribute{
					Optional:            true,
					Computed:            true,
					Default:             booldefault.StaticBool(false),
					MarkdownDescription: common.CLICKHOUSE_USER_ACCESS_MANAGEMENT_DESCRIPTION,
				},
				"named_collection_control": rschema.BoolAttribute{
					Optional:            true,
					Computed:            true,
					Default:             booldefault.StaticBool(false),
					MarkdownDescription: common.CLICKHOUSE_USER_NAMED_COLLECTION_CONTROL_DESCRIPTION,
				},
				"show_named_collections_secrets": rschema.BoolAttribute{
					Optional:            true,
					Computed:            true,
					Default:             booldefault.StaticBool(false),
					MarkdownDescription: common.CLICKHOUSE_USER_SHOW_NAMED_COLLECTIONS_SECRETS_DESCRIPTION,
				},
				"databases": rschema.ListAttribute{
					ElementType:         types.StringType,
					Optional:            true,
					MarkdownDescription: common.CLICKHOUSE_USER_DATABASES_DESCRIPTION,
					Validators: []validator.List{
						listvalidator.SizeAtLeast(1),
						listvalidator.UniqueValues(),
					},
				},
				"grants": rschema.ListAttribute{
					ElementType:         types.StringType,
					Optional:            true,
					MarkdownDescription: common.CLICKHOUSE_USER_GRANTS_DESCRIPTION,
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
					MarkdownDescription: common.CLICKHOUSE_USER_PASSWORD_DESCRIPTION,
					Attributes: map[string]rschema.Attribute{
						"type": rschema.StringAttribute{
							Required:            true,
							MarkdownDescription: common.CLICKHOUSE_USER_PASSWORD_TYPE_DESCRIPTION,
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
