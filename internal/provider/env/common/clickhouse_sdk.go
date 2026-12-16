package env

import (
	"context"
	"maps"
	"reflect"
	"slices"

	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Quotas are the one ClickHouse input the API does not split per env.
func ClickHouseQuotasToSDK(quotas map[string]ClickHouseQuotaModel) []*sdk.ClickHouseQuotaSpecInput {
	var input []*sdk.ClickHouseQuotaSpecInput

	for _, name := range SortedKeys(quotas) {
		q := quotas[name]
		var intervals []*sdk.ClickHouseQuotaIntervalSpecInput
		for _, i := range q.Intervals {
			intervals = append(intervals, &sdk.ClickHouseQuotaIntervalSpecInput{
				Duration:                        uint64(i.DurationSeconds.ValueInt64()),
				Queries:                         knownUint64Pointer(i.Queries),
				QuerySelects:                    knownUint64Pointer(i.QuerySelects),
				QueryInserts:                    knownUint64Pointer(i.QueryInserts),
				Errors:                          knownUint64Pointer(i.Errors),
				ResultRows:                      knownUint64Pointer(i.ResultRows),
				ResultBytes:                     knownUint64Pointer(i.ResultBytes),
				ReadRows:                        knownUint64Pointer(i.ReadRows),
				ReadBytes:                       knownUint64Pointer(i.ReadBytes),
				WrittenBytes:                    knownUint64Pointer(i.WrittenBytes),
				ExecutionTime:                   knownFloat64Pointer(i.ExecutionTimeSeconds),
				FailedSequentialAuthentications: knownUint64Pointer(i.FailedSequentialAuthentications),
				QueriesPerNormalizedHash:        knownUint64Pointer(i.QueriesPerNormalizedHash),
			})
		}

		var keyedBy *sdk.ClickHouseQuotaKeyedBy
		if value, ok := knownString(q.KeyedBy); ok {
			k := sdk.ClickHouseQuotaKeyedBy(value)
			keyedBy = &k
		}

		input = append(input, &sdk.ClickHouseQuotaSpecInput{
			Name:           name,
			KeyedBy:        keyedBy,
			Ipv4PrefixBits: KnownInt64Pointer(q.IPv4PrefixBits),
			Ipv6PrefixBits: KnownInt64Pointer(q.IPv6PrefixBits),
			Intervals:      intervals,
		})
	}

	return input
}

func ClickHouseSettingsToSDK[I any](settings map[string]types.String, toInput func(key string, value *string) *I) []*I {
	var input []*I
	for _, key := range SortedKeys(settings) {
		input = append(input, toInput(key, KnownStringPointer(settings[key])))
	}
	return input
}

func StringListToSDK(ctx context.Context, list types.List) ([]string, diag.Diagnostics) {
	if list.IsNull() || list.IsUnknown() {
		return nil, nil
	}

	var values []string
	diags := list.ElementsAs(ctx, &values, false)
	return values, diags
}

// Terraform has no unsigned type, so quota limits ride Int64 with a non-negative validator.
func knownUint64Pointer(value types.Int64) *uint64 {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	u := uint64(value.ValueInt64())
	return &u
}

func knownString(value types.String) (string, bool) {
	if value.IsNull() || value.IsUnknown() {
		return "", false
	}
	return value.ValueString(), true
}

// Map iteration is random; a stable order keeps requests and tests deterministic.
func SortedKeys[M any](m map[string]M) []string {
	return slices.Sorted(maps.Keys(m))
}

// A patch only touches what Terraform owns, so a dropped entry must be named or the API keeps it.
func ClickHouseNamesToDelete[M any](prior, planned map[string]M) []string {
	var deleted []string
	for _, name := range SortedKeys(prior) {
		if _, ok := planned[name]; !ok {
			deleted = append(deleted, name)
		}
	}

	return deleted
}

// Replace rewrites the whole entry and resets what the request leaves out, so an unchanged entry is not resent.
func ClickHouseChanged[I any](planned, prior []*I, name func(*I) string) []*I {
	priorByName := make(map[string]*I, len(prior))
	for _, p := range prior {
		priorByName[name(p)] = p
	}

	var changed []*I
	for _, p := range planned {
		if !reflect.DeepEqual(p, priorByName[name(p)]) {
			changed = append(changed, p)
		}
	}

	return changed
}

func WithoutNames[M any](m map[string]M, names []string) map[string]M {
	if len(names) == 0 {
		return m
	}
	kept := maps.Clone(m)
	for _, name := range names {
		delete(kept, name)
	}
	return kept
}

// Patch Replace upserts by name, so an added name colliding with an unmanaged entry would overwrite it.
func ClickHouseNamesAdded[M any](prior, planned map[string]M) []string {
	return ClickHouseNamesToDelete(planned, prior)
}

func ClickHouseCollisions(added, existing []string) []string {
	existingSet := make(map[string]bool, len(existing))
	for _, e := range existing {
		existingSet[e] = true
	}

	var collisions []string
	for _, a := range added {
		if existingSet[a] {
			collisions = append(collisions, a)
		}
	}

	return collisions
}

// The API applies every enc_value it is sent, so resending an unchanged one would undo a password changed outside Terraform.
func ClickHouseWithoutUnchangedPasswords[C ClickHouseClusterModel](clusters, prior map[string]C, withUsers func(C, map[string]ClickHouseUserModel) C) map[string]C {
	stripped := maps.Clone(clusters)
	for clusterName, c := range clusters {
		var priorUsers map[string]ClickHouseUserModel
		if p, ok := prior[clusterName]; ok {
			priorUsers = p.ClickHouseUsers()
		}
		users := maps.Clone(c.ClickHouseUsers())
		for userName, u := range c.ClickHouseUsers() {
			p, ok := priorUsers[userName]
			if !ok || u.Password == nil || p.Password == nil ||
				!u.Password.Type.Equal(p.Password.Type) || !u.Password.EncValue.Equal(p.Password.EncValue) {
				continue
			}
			u.Password = &ClickHouseUserPasswordModel{Type: u.Password.Type, EncValue: types.StringNull()}
			users[userName] = u
		}
		stripped[clusterName] = withUsers(c, users)
	}
	return stripped
}
