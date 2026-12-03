package env

import (
	"fmt"
	"math"
	"slices"
	"strconv"

	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Only entries prior state already managed: adopting a console cluster would propose deleting it.
func ClickHouseOwnedToModel[M, S any](prior map[string]M, specs []*S, name func(*S) string, toModel func(M, *S) M) map[string]M {
	if prior == nil {
		return nil
	}

	var models map[string]M
	for _, s := range specs {
		if s == nil {
			continue
		}
		if p, ok := prior[name(s)]; ok {
			if models == nil {
				models = make(map[string]M, len(prior))
			}
			models[name(s)] = toModel(p, s)
		}
	}

	return models
}

// Import and the data source take every cluster and Keeper the environment has.
func ClickHouseAllToModel[M, S any](specs []*S, name func(*S) string, toModel func(M, *S) M) map[string]M {
	var models map[string]M
	for _, s := range specs {
		if s == nil {
			continue
		}
		if models == nil {
			models = make(map[string]M, len(specs))
		}
		var prior M
		models[name(s)] = toModel(prior, s)
	}

	return models
}

// The API reports "no Keeper" as "", which the config expresses by omitting the attribute.
// The API echoes an unset value as its zero value.
func StringOrNull(value string) types.String {
	if value == "" {
		return types.StringNull()
	}
	return types.StringValue(value)
}

func Int64OrNull(value int64) types.Int64 {
	if value == 0 {
		return types.Int64Null()
	}
	return types.Int64Value(value)
}

// A null plan must read back null and an empty one empty, or the post-apply check fails.
func EmptySliceLike[M any](prior []M) []M {
	if prior == nil {
		return nil
	}
	return []M{}
}

func EmptyMapLike[M any](prior map[string]M) map[string]M {
	if prior == nil {
		return nil
	}
	return map[string]M{}
}

func ClickHouseQuotasToModel(prior map[string]ClickHouseQuotaModel, quotas []*sdk.ClickHouseQuotaSpecFragment) map[string]ClickHouseQuotaModel {
	var models map[string]ClickHouseQuotaModel
	for _, q := range quotas {
		if q == nil {
			continue
		}

		orderedIntervals := ReorderByKey(prior[q.Name].Intervals, clickHouseQuotaIntervals(q),
			func(m ClickHouseQuotaIntervalModel) string {
				return strconv.FormatInt(m.DurationSeconds.ValueInt64(), 10)
			},
			func(i *sdk.ClickHouseQuotaSpecFragment_Intervals) string { return strconv.FormatUint(i.Duration, 10) },
		)

		intervals := make([]ClickHouseQuotaIntervalModel, 0, len(orderedIntervals))
		for _, i := range orderedIntervals {
			intervals = append(intervals, ClickHouseQuotaIntervalModel{
				DurationSeconds:                 types.Int64Value(int64(i.Duration)),
				Queries:                         uint64ToModel(i.Queries),
				QuerySelects:                    uint64ToModel(i.QuerySelects),
				QueryInserts:                    uint64ToModel(i.QueryInserts),
				Errors:                          uint64ToModel(i.Errors),
				ResultRows:                      uint64ToModel(i.ResultRows),
				ResultBytes:                     uint64ToModel(i.ResultBytes),
				ReadRows:                        uint64ToModel(i.ReadRows),
				ReadBytes:                       uint64ToModel(i.ReadBytes),
				WrittenBytes:                    uint64ToModel(i.WrittenBytes),
				ExecutionTimeSeconds:            types.Float64PointerValue(i.ExecutionTime),
				FailedSequentialAuthentications: uint64ToModel(i.FailedSequentialAuthentications),
				QueriesPerNormalizedHash:        uint64ToModel(i.QueriesPerNormalizedHash),
			})
		}

		if models == nil {
			models = make(map[string]ClickHouseQuotaModel, len(quotas))
		}
		models[q.Name] = ClickHouseQuotaModel{
			KeyedBy:        types.StringValue(string(q.KeyedBy)),
			IPv4PrefixBits: types.Int64PointerValue(q.Ipv4PrefixBits),
			IPv6PrefixBits: types.Int64PointerValue(q.Ipv6PrefixBits),
			Intervals:      intervals,
		}
	}

	if models == nil {
		return EmptyMapLike(prior)
	}
	return models
}

func clickHouseQuotaIntervals(q *sdk.ClickHouseQuotaSpecFragment) []*sdk.ClickHouseQuotaSpecFragment_Intervals {
	return slices.DeleteFunc(slices.Clone(q.Intervals), func(i *sdk.ClickHouseQuotaSpecFragment_Intervals) bool { return i == nil })
}

func uint64ToModel(value *uint64) types.Int64 {
	if value == nil {
		return types.Int64Null()
	}
	return types.Int64Value(int64(*value))
}

// Null and empty echoes mirror the prior value, or the post-apply plan/state check fails.
func StringListToModel(prior types.List, values []string) types.List {
	if len(values) == 0 {
		if prior.IsNull() || prior.IsUnknown() {
			return types.ListNull(types.StringType)
		}
		return types.ListValueMust(types.StringType, []attr.Value{})
	}

	ordered := values
	if !prior.IsNull() && !prior.IsUnknown() {
		var priorValues []string
		for _, e := range prior.Elements() {
			if s, ok := e.(types.String); ok && !s.IsNull() && !s.IsUnknown() {
				priorValues = append(priorValues, s.ValueString())
			}
		}
		ordered = reorderStrings(priorValues, values)
	}

	elements := make([]attr.Value, 0, len(ordered))
	for _, v := range ordered {
		elements = append(elements, types.StringValue(v))
	}

	return types.ListValueMust(types.StringType, elements)
}

// The API takes UInt64 quota durations and limits, but Terraform's Int64 tops out at MaxInt64; a larger one would wrap negative.
func ValidateClickHouseQuotaLimits(cluster string, quotas []*sdk.ClickHouseQuotaSpecFragment) diag.Diagnostics {
	var diags diag.Diagnostics
	for _, q := range quotas {
		if q == nil {
			continue
		}
		for _, i := range clickHouseQuotaIntervals(q) {
			limits := []struct {
				name  string
				value *uint64
			}{
				{"duration", &i.Duration},
				{"queries", i.Queries},
				{"query_selects", i.QuerySelects},
				{"query_inserts", i.QueryInserts},
				{"errors", i.Errors},
				{"result_rows", i.ResultRows},
				{"result_bytes", i.ResultBytes},
				{"read_rows", i.ReadRows},
				{"read_bytes", i.ReadBytes},
				{"written_bytes", i.WrittenBytes},
				{"failed_sequential_authentications", i.FailedSequentialAuthentications},
				{"queries_per_normalized_hash", i.QueriesPerNormalizedHash},
			}
			for _, l := range limits {
				if l.value != nil && *l.value > math.MaxInt64 {
					diags.AddError("ClickHouse Quota Limit Out of Range",
						fmt.Sprintf("Quota %q in cluster %q sets %s to %d, above the largest value Terraform can hold (%d). Lower it, or remove it for no limit, outside Terraform.", q.Name, cluster, l.name, *l.value, int64(math.MaxInt64)))
				}
			}
		}
	}
	return diags
}
