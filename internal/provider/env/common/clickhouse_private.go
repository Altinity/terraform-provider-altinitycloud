package env

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

const (
	clickHouseImportKey      = "clickhouse_import"
	clickHouseUnconfirmedKey = "clickhouse_unconfirmed"
)

type ClickHouseNames struct {
	Clusters []string `json:"clusters,omitempty"`
	Keepers  []string `json:"keepers,omitempty"`
}

func (n ClickHouseNames) IsEmpty() bool {
	return len(n.Clusters) == 0 && len(n.Keepers) == 0
}

func (n ClickHouseNames) Union(other ClickHouseNames) ClickHouseNames {
	union := func(a, b []string) []string {
		return slices.Compact(slices.Sorted(slices.Values(append(slices.Clone(a), b...))))
	}
	return ClickHouseNames{Clusters: union(n.Clusters, other.Clusters), Keepers: union(n.Keepers, other.Keepers)}
}

type privateGetter interface {
	GetKey(ctx context.Context, key string) ([]byte, diag.Diagnostics)
}

type privateSetter interface {
	SetKey(ctx context.Context, key string, value []byte) diag.Diagnostics
}

func setClickHouseNames(ctx context.Context, private privateSetter, key string, names ClickHouseNames) diag.Diagnostics {
	if names.IsEmpty() {
		return private.SetKey(ctx, key, nil)
	}
	value, err := json.Marshal(names)
	if err != nil {
		var diags diag.Diagnostics
		diags.AddError("Unable to Record ClickHouse Entries", err.Error())
		return diags
	}
	return private.SetKey(ctx, key, value)
}

func getClickHouseNames(ctx context.Context, private privateGetter, key string) (ClickHouseNames, diag.Diagnostics) {
	var names ClickHouseNames
	value, diags := private.GetKey(ctx, key)
	if diags.HasError() || len(value) == 0 {
		return names, diags
	}
	if err := json.Unmarshal(value, &names); err != nil {
		diags.AddError("Unable to Read Recorded ClickHouse Entries", err.Error())
	}
	return names, diags
}

func SetClickHouseImport(ctx context.Context, private privateSetter, imported ClickHouseNames) diag.Diagnostics {
	return setClickHouseNames(ctx, private, clickHouseImportKey, imported)
}

func GetClickHouseImport(ctx context.Context, private privateGetter) (ClickHouseNames, diag.Diagnostics) {
	return getClickHouseNames(ctx, private, clickHouseImportKey)
}

func ClearClickHouseImport(ctx context.Context, private privateSetter) diag.Diagnostics {
	return setClickHouseNames(ctx, private, clickHouseImportKey, ClickHouseNames{})
}

// Entries a failed update recorded without knowing whether the API created them. State alone
// cannot tell them apart, so until a refresh settles them the next update resends them whole.
func SetClickHouseUnconfirmed(ctx context.Context, private privateSetter, unconfirmed ClickHouseNames) diag.Diagnostics {
	return setClickHouseNames(ctx, private, clickHouseUnconfirmedKey, unconfirmed)
}

func GetClickHouseUnconfirmed(ctx context.Context, private privateGetter) (ClickHouseNames, diag.Diagnostics) {
	return getClickHouseNames(ctx, private, clickHouseUnconfirmedKey)
}

func ClearClickHouseUnconfirmed(ctx context.Context, private privateSetter) diag.Diagnostics {
	return setClickHouseNames(ctx, private, clickHouseUnconfirmedKey, ClickHouseNames{})
}
