package common

import (
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"

	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/modifiers"
	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/validators"
	"github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var DomainRegex = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,63}([.][a-z0-9][a-z0-9-]{0,63})+$")

func GetCommonCustomDomainAttribute(required, optional, computed bool) rschema.StringAttribute {
	return GetCustomDomainAttribute(required, optional, computed, CUSTOM_DOMAIN_DESCRIPTION)
}

func GetCommonCustomDomainsAttribute(required, optional, computed bool) rschema.ListAttribute {
	return GetCustomDomainsAttribute(required, optional, computed, CUSTOM_DOMAINS_DESCRIPTION)
}

func GetCustomDomainAttribute(required, optional, computed bool, description string) rschema.StringAttribute {
	return rschema.StringAttribute{
		Required:            required,
		Optional:            optional,
		Computed:            computed,
		MarkdownDescription: description,
		DeprecationMessage:  "Use `custom_domains` instead.",
		Validators: []validator.String{
			stringvalidator.RegexMatches(
				DomainRegex,
				"invalid domain format",
			),
			stringvalidator.ConflictsWith(path.MatchRoot("custom_domains")),
		},
	}
}

func GetCustomDomainsAttribute(required, optional, computed bool, description string) rschema.ListAttribute {
	return rschema.ListAttribute{
		ElementType:         types.StringType,
		Required:            required,
		Optional:            optional,
		Computed:            computed,
		MarkdownDescription: description,
		Validators: []validator.List{
			listvalidator.SizeAtLeast(1),
			listvalidator.ValueStringsAre(
				stringvalidator.RegexMatches(
					DomainRegex,
					"invalid domain format",
				),
			),
			listvalidator.ConflictsWith(path.MatchRoot("custom_domain")),
		},
	}
}

func GetMaintenanceWindowAttribute(required, optional, computed bool) rschema.ListNestedAttribute {
	return rschema.ListNestedAttribute{
		Optional:            optional,
		Required:            required,
		Computed:            computed,
		MarkdownDescription: MAINTENANCE_WINDOW_DESCRIPTION,
		Validators: []validator.List{
			listvalidator.SizeAtLeast(1),
		},
		NestedObject: rschema.NestedAttributeObject{
			Attributes: map[string]rschema.Attribute{
				"name": rschema.StringAttribute{
					Required:            true,
					MarkdownDescription: MAINTENANCE_WINDOW_NAME_DESCRIPTION,
				},
				"enabled": rschema.BoolAttribute{
					Optional:            true,
					Computed:            true,
					MarkdownDescription: MAINTENANCE_WINDOW_ENABLED_DESCRIPTION,
					Default:             booldefault.StaticBool(false),
				},
				"hour": rschema.Int64Attribute{
					Required:            true,
					MarkdownDescription: MAINTENANCE_WINDOW_HOUR_DESCRIPTION,
					Validators: []validator.Int64{
						int64validator.AtLeast(0),
						int64validator.AtMost(23),
					},
				},
				"length_in_hours": rschema.Int64Attribute{
					Required:            true,
					MarkdownDescription: MAINTENANCE_WINDOW_LENGTH_IN_HOURS_DESCRIPTION,
					Validators: []validator.Int64{
						int64validator.AtLeast(4),
						int64validator.AtMost(24),
					},
				},
				"days": rschema.ListAttribute{
					ElementType:         types.StringType,
					Required:            true,
					MarkdownDescription: MAINTENANCE_WINDOW_DAYS_DESCRIPTION,
					Validators: []validator.List{
						listvalidator.ValueStringsAre(
							stringvalidator.OneOf([]string{
								string(client.DayMonday),
								string(client.DayTuesday),
								string(client.DayWednesday),
								string(client.DayThursday),
								string(client.DayFriday),
								string(client.DaySaturday),
								string(client.DaySunday)}...,
							),
						),
					},
				},
			},
		},
	}
}

func GetCIDRAttribute(required, optional, computed bool) rschema.StringAttribute {
	return rschema.StringAttribute{
		Optional:            optional,
		Required:            required,
		Computed:            computed,
		MarkdownDescription: CIDR_DESCRIPTION,
		Validators: []validator.String{
			validators.PrivateCIDRWithMaxPrefix(21),
		},
		PlanModifiers: []planmodifier.String{
			modifiers.ImmutableString(),
		},
	}
}

func GetZonesAttribute(required, optional, computed bool, description string) rschema.ListAttribute {
	return rschema.ListAttribute{
		ElementType:         types.StringType,
		Required:            required,
		Optional:            optional,
		Computed:            computed,
		MarkdownDescription: description,
		Validators: []validator.List{
			listvalidator.SizeAtLeast(1),
		},
	}
}

func GetLoadBalancingStrategyAttribute(required, optional, computed bool) rschema.StringAttribute {
	return rschema.StringAttribute{
		Optional:            optional,
		Required:            required,
		Computed:            computed,
		Default:             stringdefault.StaticString(string(client.LoadBalancingStrategyZoneBestEffort)),
		MarkdownDescription: LOAD_BALANCING_STRATEGY_DESCRIPTION,
		Validators: []validator.String{
			stringvalidator.OneOf([]string{
				string(client.LoadBalancingStrategyRoundRobin),
				string(client.LoadBalancingStrategyZoneBestEffort)}...,
			),
		},
	}
}

func GetNodeGroupsAttribute(required, optional, computed bool, nodeTypeDescription string) rschema.ListNestedAttribute {
	return rschema.ListNestedAttribute{
		NestedObject:        GetNodeGroupAttribute(nodeTypeDescription),
		Optional:            optional,
		Required:            required,
		Computed:            computed,
		MarkdownDescription: NODE_GROUP_DESCRIPTION,
		Validators: []validator.List{
			listvalidator.SizeAtLeast(1),
		},
	}
}

func GetRegionAttribute(required, optional, computed bool, description string) rschema.StringAttribute {
	return rschema.StringAttribute{
		Optional:            optional,
		Required:            required,
		Computed:            computed,
		MarkdownDescription: description,
		PlanModifiers: []planmodifier.String{
			modifiers.ImmutableString(),
		},
		Validators: []validator.String{
			stringvalidator.LengthAtLeast(1),
		},
	}
}

func GetMFAAttribute(required, optional, computed bool) rschema.BoolAttribute {
	return rschema.BoolAttribute{
		Required:            required,
		Optional:            optional,
		Computed:            computed,
		MarkdownDescription: MFA_DESCRIPTION,
		Default:             booldefault.StaticBool(true),
	}
}

func GetForceDestroyAttribute(required, optional, computed bool) rschema.BoolAttribute {
	return rschema.BoolAttribute{
		Required:            required,
		Optional:            optional,
		Computed:            computed,
		MarkdownDescription: FORCE_DESTROY_DESCRIPTION,
		Default:             booldefault.StaticBool(false),
	}
}

func GetAllowClickHouseDataLossAttribute() rschema.BoolAttribute {
	return rschema.BoolAttribute{
		Optional:            true,
		Computed:            true,
		MarkdownDescription: ALLOW_CLICKHOUSE_DATA_LOSS_DESCRIPTION,
		Default:             booldefault.StaticBool(false),
	}
}

func GetForceDestroyClustersAttribute(required, optional, computed bool) rschema.BoolAttribute {
	return rschema.BoolAttribute{
		Required:            required,
		Optional:            optional,
		Computed:            computed,
		MarkdownDescription: FORCE_DESTROY_CLUSTERS_DESCRIPTION,
		Default:             booldefault.StaticBool(false),
	}
}

func GetSkipProvisioningOnDestroyAttribute(required, optional, computed bool) rschema.BoolAttribute {
	return rschema.BoolAttribute{
		Required:            required,
		Optional:            optional,
		Computed:            computed,
		MarkdownDescription: SKIP_PROVISIONING_ON_DESTROY_DESCRIPTION,
		Default:             booldefault.StaticBool(false),
	}
}

func GetAllowDeleteWhileDisconnectedAttribute(required, optional, computed bool) rschema.BoolAttribute {
	return rschema.BoolAttribute{
		Required:            required,
		Optional:            optional,
		Computed:            computed,
		MarkdownDescription: ALLOW_DELETE_WHILE_DISCONNECTED_DESCRIPTION,
		Default:             booldefault.StaticBool(false),
	}
}

func GetReservationsAttribute(required, optional, computed bool) rschema.SetAttribute {
	// The default only takes effect on an Optional+Computed attribute (config may
	// be null); on a Required attribute it can never fire, so skip it.
	var planModifiers []planmodifier.Set
	if computed {
		planModifiers = []planmodifier.Set{
			modifiers.DefaultSet(types.StringType, []attr.Value{
				types.StringValue(string(client.NodeReservationClickhouse)),
				types.StringValue(string(client.NodeReservationSystem)),
				types.StringValue(string(client.NodeReservationZookeeper)),
			}),
		}
	}

	return rschema.SetAttribute{
		ElementType:         types.StringType,
		Required:            required,
		Optional:            optional,
		Computed:            computed,
		MarkdownDescription: NODE_GROUP_RESERVATIONS_DESCRIPTION,
		PlanModifiers:       planModifiers,
		Validators: []validator.Set{
			setvalidator.SizeAtLeast(1),
			setvalidator.ValueStringsAre(
				stringvalidator.OneOf([]string{
					string(client.NodeReservationClickhouse),
					string(client.NodeReservationSystem),
					string(client.NodeReservationZookeeper)}...,
				),
			),
		},
	}
}

func GetTagsAttribute(required, optional, computed bool, description string) rschema.ListNestedAttribute {
	return rschema.ListNestedAttribute{
		NestedObject:        KeyValueAttribute,
		Optional:            optional,
		Required:            required,
		Computed:            computed,
		MarkdownDescription: description,
		Validators: []validator.List{
			listvalidator.SizeAtLeast(1),
		},
	}
}

var PendingDeleteAttribute = rschema.BoolAttribute{
	Required:            false,
	Optional:            false,
	Computed:            true,
	MarkdownDescription: STATUS_PENDING_DELETE_DESCRIPTION,
}

var SpecRevisionAttribute = rschema.Int64Attribute{
	Computed:            true,
	MarkdownDescription: STATUS_SPEC_REVISION_DESCRIPTION,
}

func GetMetricsEndpointAttribute(required, optional, computed bool) rschema.SingleNestedAttribute {
	return rschema.SingleNestedAttribute{
		Optional:            optional,
		Required:            required,
		Computed:            computed,
		MarkdownDescription: METRICS_ENDPOINT_DESCRIPTION,
		PlanModifiers: []planmodifier.Object{
			modifiers.DefaultObject(map[string]attr.Value{
				"enabled":          types.BoolValue(false),
				"source_ip_ranges": types.ListNull(types.StringType),
			}),
		},
		Attributes: map[string]rschema.Attribute{
			"enabled": rschema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: METRICS_ENDPOINT_ENABLED_DESCRIPTION,
				Default:             booldefault.StaticBool(false),
			},
			"source_ip_ranges": rschema.ListAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				MarkdownDescription: METRICS_ENDPOINT_SOURCE_IP_RANGES_DESCRIPTION,
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
					listvalidator.ValueStringsAre(
						validators.CIDR(),
					),
				},
			},
		},
	}
}

func GetDatadogAttribute(required, optional, computed bool) rschema.SingleNestedAttribute {
	return rschema.SingleNestedAttribute{
		Optional:            optional,
		Required:            required,
		Computed:            computed,
		MarkdownDescription: DATADOG_DESCRIPTION,
		Attributes: map[string]rschema.Attribute{
			"enabled": rschema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: DATADOG_ENABLED_DESCRIPTION,
				Default:             booldefault.StaticBool(false),
			},
			"enc_api_key": rschema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				MarkdownDescription: DATADOG_ENC_API_KEY_DESCRIPTION,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"domain": rschema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: DATADOG_DOMAIN_DESCRIPTION,
				Default:             stringdefault.StaticString("datadoghq.com"),
			},
			"logs_enabled": rschema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: DATADOG_LOGS_ENABLED_DESCRIPTION,
				Default:             booldefault.StaticBool(false),
			},
			"metrics_enabled": rschema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: DATADOG_METRICS_ENABLED_DESCRIPTION,
				Default:             booldefault.StaticBool(false),
			},
		},
	}
}

var WaitForAppliedSpecRevisionAttribute = rschema.Int64Attribute{
	Optional:            true,
	MarkdownDescription: STATUS_WAIT_FOR_APPLIED_SPEC_REVISION_DESCRIPTION,
}

var VerboseAttribute = rschema.BoolAttribute{
	Optional:            true,
	Computed:            true,
	MarkdownDescription: VERBOSE_DESCRIPTION,
	Default:             booldefault.StaticBool(true),
}

var AppliedSpecRevisionAttribute = rschema.Int64Attribute{
	Computed:            true,
	MarkdownDescription: STATUS_APPLIED_SPEC_REVISION_DESCRIPTION,
}

var IDAttribute = rschema.StringAttribute{
	Computed:            true,
	MarkdownDescription: ID_DESCRIPTION,
	PlanModifiers: []planmodifier.String{
		stringplanmodifier.UseStateForUnknown(),
	},
}

var NameAttribute = rschema.StringAttribute{
	Required:            true,
	MarkdownDescription: NAME_DESCRIPTION,
	PlanModifiers: []planmodifier.String{
		stringplanmodifier.RequiresReplace(),
	},
}

var SourceIPRangesAttribute = rschema.ListAttribute{
	ElementType:         types.StringType,
	Optional:            true,
	MarkdownDescription: SOURCE_IP_RANGES_DESCRIPTION,
	Validators: []validator.List{
		listvalidator.SizeAtLeast(1),
		listvalidator.ValueStringsAre(
			validators.CIDR(),
		),
	},
}

var KeyValueAttribute = rschema.NestedAttributeObject{
	Attributes: map[string]rschema.Attribute{
		"key": rschema.StringAttribute{
			Required:            true,
			MarkdownDescription: KEY_DESCRIPTION,
		},
		"value": rschema.StringAttribute{
			Required:            true,
			MarkdownDescription: VALUE_DESCRIPTION,
		},
	},
}

func GetNodeGroupAttribute(nodeTypeDescription string) rschema.NestedAttributeObject {
	return rschema.NestedAttributeObject{
		Attributes: map[string]rschema.Attribute{
			"name": rschema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: NODE_GROUP_NAME_DESCRIPTION,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"node_type": rschema.StringAttribute{
				Required:            true,
				MarkdownDescription: nodeTypeDescription,
			},
			"capacity_per_zone": rschema.Int64Attribute{
				Required:            true,
				MarkdownDescription: NODE_GROUP_CAPACITY_PER_ZONE_DESCRIPTION,
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"zones": rschema.ListAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				MarkdownDescription: NODE_GROUP_ZONES_DEFAULT_DESCRIPTION,
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
				},
			},
			"reservations": GetReservationsAttribute(true, false, false),
		},
	}
}

var EnabledAttribute = rschema.BoolAttribute{
	Optional:            true,
	Computed:            true,
	MarkdownDescription: LOAD_BALANCER_ENABLED_DESCRIPTION,
	Default:             booldefault.StaticBool(false),
}

var LoadBalancerDefaultObject = types.ObjectValueMust(
	map[string]attr.Type{
		"enabled":          types.BoolType,
		"source_ip_ranges": types.ListType{ElemType: types.StringType},
	},
	map[string]attr.Value{
		"enabled":          types.BoolValue(false),
		"source_ip_ranges": types.ListNull(types.StringType),
	},
)

func GetAssumableRolesAttribute(required, optional, computed bool) rschema.SetNestedAttribute {
	return rschema.SetNestedAttribute{
		NestedObject: rschema.NestedAttributeObject{
			Attributes: map[string]rschema.Attribute{
				"role_arn": rschema.StringAttribute{
					Required:            true,
					MarkdownDescription: ASSUMABLE_ROLE_ARN_DESCRIPTION,
				},
			},
		},
		Optional:            optional,
		Required:            required,
		Computed:            computed,
		MarkdownDescription: ASSUMABLE_ROLES_DESCRIPTION,
		Validators: []validator.Set{
			setvalidator.SizeAtLeast(1),
			validators.UniqueAssumableRoleARNs(),
		},
	}
}
