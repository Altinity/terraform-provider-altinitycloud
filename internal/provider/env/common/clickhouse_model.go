package env

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Quotas are the one ClickHouse type the API shares across envs; every other model lives in its env package.
type ClickHouseQuotaModel struct {
	KeyedBy        types.String                   `tfsdk:"keyed_by"`
	IPv4PrefixBits types.Int64                    `tfsdk:"ipv4_prefix_bits"`
	IPv6PrefixBits types.Int64                    `tfsdk:"ipv6_prefix_bits"`
	Intervals      []ClickHouseQuotaIntervalModel `tfsdk:"intervals"`
}

type ClickHouseQuotaIntervalModel struct {
	DurationSeconds                 types.Int64   `tfsdk:"duration"`
	Queries                         types.Int64   `tfsdk:"queries"`
	QuerySelects                    types.Int64   `tfsdk:"query_selects"`
	QueryInserts                    types.Int64   `tfsdk:"query_inserts"`
	Errors                          types.Int64   `tfsdk:"errors"`
	ResultRows                      types.Int64   `tfsdk:"result_rows"`
	ResultBytes                     types.Int64   `tfsdk:"result_bytes"`
	ReadRows                        types.Int64   `tfsdk:"read_rows"`
	ReadBytes                       types.Int64   `tfsdk:"read_bytes"`
	WrittenBytes                    types.Int64   `tfsdk:"written_bytes"`
	ExecutionTimeSeconds            types.Float64 `tfsdk:"execution_time"`
	FailedSequentialAuthentications types.Int64   `tfsdk:"failed_sequential_authentications"`
	QueriesPerNormalizedHash        types.Int64   `tfsdk:"queries_per_normalized_hash"`
}
