package env

import (
	"context"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"

	clientsupport "github.com/altinity/terraform-provider-altinitycloud/internal/provider/common"
	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// Only entries prior state already managed: adopting a console cluster would propose deleting it.
func ClickHouseOwnedToModel[M, S any](prior map[string]M, specs []*S, name func(*S) string, toModel func(M, *S) M) map[string]M {
	if prior == nil {
		return nil
	}

	models := make(map[string]M, len(prior))
	for _, s := range specs {
		if s == nil {
			continue
		}
		if p, ok := prior[name(s)]; ok {
			models[name(s)] = toModel(p, s)
		}
	}

	return models
}

// The data source takes every cluster and Keeper the environment has, as an empty map rather than null when there are none.
func ClickHouseAllToModel[M, S any](specs []*S, name func(*S) string, toModel func(M, *S) M) map[string]M {
	models := make(map[string]M, len(specs))
	for _, s := range specs {
		if s == nil {
			continue
		}
		var prior M
		models[name(s)] = toModel(prior, s)
	}

	return models
}

// A failed apply may still have created the added entries; the next refresh drops the ones it did not.
func RecordAddedClickHouse[M any](ctx context.Context, state *tfsdk.State, attribute string, prior, planned map[string]M) ([]string, diag.Diagnostics) {
	added := ClickHouseNamesAdded(prior, planned)
	if len(added) == 0 {
		return nil, nil
	}

	merged := make(map[string]M, len(prior)+len(added))
	maps.Copy(merged, prior)
	for _, name := range added {
		merged[name] = planned[name]
	}
	diags := state.SetAttribute(ctx, path.Root(attribute), merged)
	if diags.HasError() {
		return added, diags
	}

	// State cannot hold unknowns; the refresh fills these from the API.
	raw, err := tftypes.Transform(state.Raw, func(_ *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if !v.IsKnown() {
			return tftypes.NewValue(v.Type(), nil), nil
		}
		return v, nil
	})
	if err != nil {
		diags.AddError("Unable to Record Added ClickHouse Entries", err.Error())
		return added, diags
	}
	state.Raw = raw
	return added, diags
}

// The API echoes an unset value, such as "no Keeper", as its zero value; the config omits the attribute instead.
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

func EmptyIfNil[M any](m map[string]M) map[string]M {
	if m == nil {
		return map[string]M{}
	}
	return m
}

func EmptySliceIfNil[M any](s []M) []M {
	if s == nil {
		return []M{}
	}
	return s
}

func EmptyStringListIfNull(list types.List) types.List {
	if list.IsNull() {
		return types.ListValueMust(types.StringType, []attr.Value{})
	}
	return list
}

func EmptyMapLike[M any](prior map[string]M) map[string]M {
	if prior == nil {
		return nil
	}
	return map[string]M{}
}

func ClickHouseQuotasToModel(prior map[string]ClickHouseQuotaModel, quotas []*sdk.ClickHouseQuotaSpecFragment) map[string]ClickHouseQuotaModel {
	models := make(map[string]ClickHouseQuotaModel, len(quotas))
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

		models[q.Name] = ClickHouseQuotaModel{
			KeyedBy:        types.StringValue(string(q.KeyedBy)),
			IPv4PrefixBits: types.Int64PointerValue(q.Ipv4PrefixBits),
			IPv6PrefixBits: types.Int64PointerValue(q.Ipv6PrefixBits),
			Intervals:      intervals,
		}
	}

	if len(models) == 0 {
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

// Platform-injected users can never be declared, so keeping them would diverge state from plan.
func ClickHouseUsersToModel(prior map[string]ClickHouseUserModel, users []ClickHouseUserSpec) map[string]ClickHouseUserModel {
	models := make(map[string]ClickHouseUserModel, len(users))
	for _, u := range users {
		if slices.Contains(clientsupport.ReservedClickHouseUsers, u.Name) {
			continue
		}
		models[u.Name] = clickHouseUserToModel(prior[u.Name], u)
	}

	if len(models) == 0 {
		return EmptyMapLike(prior)
	}
	return models
}

func ClickHouseAllUsersToModel(users []ClickHouseUserSpec) map[string]ClickHouseUserModel {
	models := make(map[string]ClickHouseUserModel, len(users))
	for _, u := range users {
		if slices.Contains(clientsupport.ReservedClickHouseUsers, u.Name) {
			continue
		}
		model := clickHouseUserToModel(ClickHouseUserModel{}, u)
		model.Databases = EmptyStringListIfNull(model.Databases)
		model.Grants = EmptyStringListIfNull(model.Grants)
		if model.Networks == nil {
			model.Networks = &ClickHouseUserNetworksModel{Ips: types.ListNull(types.StringType)}
		}
		model.Networks.Ips = EmptyStringListIfNull(model.Networks.Ips)
		models[u.Name] = model
	}

	return models
}

func clickHouseUserToModel(prior ClickHouseUserModel, u ClickHouseUserSpec) ClickHouseUserModel {
	// The API never returns enc_value, so it can only come from the config.
	encValue := types.StringNull()
	if prior.Password != nil {
		encValue = prior.Password.EncValue
	}

	// The API always returns networks, so an omitted block stays null unless it lists addresses.
	var networks *ClickHouseUserNetworksModel
	if prior.Networks != nil || len(u.Ips) > 0 {
		priorIps := types.ListNull(types.StringType)
		if prior.Networks != nil {
			priorIps = prior.Networks.Ips
		}
		networks = &ClickHouseUserNetworksModel{Ips: StringListToModel(priorIps, u.Ips)}
	}

	return ClickHouseUserModel{
		Profile:                     StringOrNull(u.Profile),
		Quota:                       StringOrNull(u.Quota),
		Networks:                    networks,
		AccessManagement:            types.BoolValue(u.AccessManagement),
		NamedCollectionControl:      types.BoolValue(u.NamedCollectionControl),
		ShowNamedCollectionsSecrets: types.BoolValue(u.ShowNamedCollectionsSecrets),
		Databases:                   StringListToModel(prior.Databases, u.Databases),
		Grants:                      StringListToModel(prior.Grants, u.Grants),
		Password: &ClickHouseUserPasswordModel{
			Type:     types.StringValue(u.PasswordType),
			EncValue: encValue,
		},
	}
}

func ClickHouseProfilesToModel(prior map[string]ClickHouseProfileModel, profiles []ClickHouseProfileSpec) map[string]ClickHouseProfileModel {
	if len(profiles) == 0 {
		return EmptyMapLike(prior)
	}

	models := make(map[string]ClickHouseProfileModel, len(profiles))
	for _, p := range profiles {
		models[p.Name] = ClickHouseProfileModel{Settings: ClickHouseSettingsToModel(prior[p.Name].Settings, p.Settings)}
	}

	return models
}

func ClickHouseSettingsToModel(prior, settings []ClickHouseSettingModel) []ClickHouseSettingModel {
	if len(settings) == 0 {
		return EmptySliceLike(prior)
	}
	key := func(m ClickHouseSettingModel) string { return m.Key.ValueString() }
	return ReorderByKey(prior, settings, key, key)
}

// The data source has no config whose null to echo, so nested collections are empty when there is nothing.
func ClickHouseProfilesForDataSource(profiles map[string]ClickHouseProfileModel) map[string]ClickHouseProfileModel {
	profiles = EmptyIfNil(profiles)
	for name, p := range profiles {
		p.Settings = EmptySliceIfNil(p.Settings)
		profiles[name] = p
	}
	return profiles
}
