package common

import (
	"github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/float64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var clickHouseQuotaKeyedBy = []string{
	string(client.ClickHouseQuotaKeyedByNone),
	string(client.ClickHouseQuotaKeyedByClientKey),
	string(client.ClickHouseQuotaKeyedByIPAddress),
	string(client.ClickHouseQuotaKeyedByForwardedIPAddress),
	string(client.ClickHouseQuotaKeyedByNormalizedQueryHash),
}

func GetClickHouseQuotasAttribute() rschema.MapNestedAttribute {
	return rschema.MapNestedAttribute{
		Optional:            true,
		MarkdownDescription: CLICKHOUSE_QUOTAS_DESCRIPTION,
		Validators: []validator.Map{
			mapvalidator.KeysAre(stringvalidator.LengthAtLeast(1)),
		},
		NestedObject: rschema.NestedAttributeObject{
			Attributes: map[string]rschema.Attribute{
				"keyed_by": rschema.StringAttribute{
					Optional:            true,
					Computed:            true,
					Default:             stringdefault.StaticString(string(client.ClickHouseQuotaKeyedByNone)),
					MarkdownDescription: CLICKHOUSE_QUOTA_KEYED_BY_DESCRIPTION,
					Validators: []validator.String{
						stringvalidator.OneOf(clickHouseQuotaKeyedBy...),
					},
				},
				"ipv4_prefix_bits": rschema.Int64Attribute{
					Optional:            true,
					MarkdownDescription: CLICKHOUSE_QUOTA_IPV4_PREFIX_BITS_DESCRIPTION,
					Validators: []validator.Int64{
						int64validator.Between(0, 32),
					},
				},
				"ipv6_prefix_bits": rschema.Int64Attribute{
					Optional:            true,
					MarkdownDescription: CLICKHOUSE_QUOTA_IPV6_PREFIX_BITS_DESCRIPTION,
					Validators: []validator.Int64{
						int64validator.Between(0, 128),
					},
				},
				"intervals": getClickHouseQuotaIntervalsAttribute(),
			},
		},
	}
}

func getClickHouseQuotaIntervalsAttribute() rschema.ListNestedAttribute {
	return rschema.ListNestedAttribute{
		Required:            true,
		MarkdownDescription: CLICKHOUSE_QUOTA_INTERVALS_DESCRIPTION,
		Validators: []validator.List{
			listvalidator.SizeBetween(1, 1),
		},
		NestedObject: rschema.NestedAttributeObject{
			Attributes: map[string]rschema.Attribute{
				"duration": rschema.Int64Attribute{
					Required:            true,
					MarkdownDescription: CLICKHOUSE_QUOTA_INTERVAL_DURATION_DESCRIPTION,
					Validators: []validator.Int64{
						int64validator.AtLeast(1),
					},
				},
				"queries":                           getClickHouseQuotaLimitAttribute(CLICKHOUSE_QUOTA_QUERIES_DESCRIPTION),
				"query_selects":                     getClickHouseQuotaLimitAttribute(CLICKHOUSE_QUOTA_QUERY_SELECTS_DESCRIPTION),
				"query_inserts":                     getClickHouseQuotaLimitAttribute(CLICKHOUSE_QUOTA_QUERY_INSERTS_DESCRIPTION),
				"errors":                            getClickHouseQuotaLimitAttribute(CLICKHOUSE_QUOTA_ERRORS_DESCRIPTION),
				"result_rows":                       getClickHouseQuotaLimitAttribute(CLICKHOUSE_QUOTA_RESULT_ROWS_DESCRIPTION),
				"result_bytes":                      getClickHouseQuotaLimitAttribute(CLICKHOUSE_QUOTA_RESULT_BYTES_DESCRIPTION),
				"read_rows":                         getClickHouseQuotaLimitAttribute(CLICKHOUSE_QUOTA_READ_ROWS_DESCRIPTION),
				"read_bytes":                        getClickHouseQuotaLimitAttribute(CLICKHOUSE_QUOTA_READ_BYTES_DESCRIPTION),
				"written_bytes":                     getClickHouseQuotaLimitAttribute(CLICKHOUSE_QUOTA_WRITTEN_BYTES_DESCRIPTION),
				"failed_sequential_authentications": getClickHouseQuotaLimitAttribute(CLICKHOUSE_QUOTA_FAILED_AUTH_DESCRIPTION),
				"queries_per_normalized_hash":       getClickHouseQuotaLimitAttribute(CLICKHOUSE_QUOTA_QUERIES_PER_HASH_DESCRIPTION),
				"execution_time": rschema.Float64Attribute{
					Optional:            true,
					MarkdownDescription: CLICKHOUSE_QUOTA_EXECUTION_TIME_DESCRIPTION,
					Validators: []validator.Float64{
						float64validator.AtLeast(0),
					},
				},
			},
		},
	}
}

func getClickHouseQuotaLimitAttribute(description string) rschema.Int64Attribute {
	return rschema.Int64Attribute{
		Optional:            true,
		MarkdownDescription: description,
		Validators: []validator.Int64{
			int64validator.AtLeast(0),
		},
	}
}
