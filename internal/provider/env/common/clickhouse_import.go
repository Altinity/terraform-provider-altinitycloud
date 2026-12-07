package env

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
)

const clickHouseImportKey = "clickhouse_import"

type ClickHouseImport struct {
	Clusters []string `json:"clusters,omitempty"`
	Keepers  []string `json:"keepers,omitempty"`
}

func (i ClickHouseImport) IsEmpty() bool {
	return len(i.Clusters) == 0 && len(i.Keepers) == 0
}

type privateGetter interface {
	GetKey(ctx context.Context, key string) ([]byte, diag.Diagnostics)
}

type privateSetter interface {
	SetKey(ctx context.Context, key string, value []byte) diag.Diagnostics
}

func ParseClickHouseImportID(id string) (string, ClickHouseImport, error) {
	var imported ClickHouseImport
	envName, entries, hasEntries := strings.Cut(id, ":")
	if envName == "" {
		return "", imported, errors.New("the environment name is empty")
	}
	if !hasEntries {
		return envName, imported, nil
	}

	seen := map[string]bool{}
	for _, entry := range strings.Split(entries, ";") {
		key, list, ok := strings.Cut(entry, "=")
		if !ok {
			return "", imported, fmt.Errorf("%q is not in key=names form", entry)
		}
		if seen[key] {
			return "", imported, fmt.Errorf("%q is given more than once", key)
		}
		seen[key] = true

		names, err := parseClickHouseImportNames(key, list)
		if err != nil {
			return "", imported, err
		}
		switch key {
		case "clusters":
			imported.Clusters = names
		case "keepers":
			imported.Keepers = names
		default:
			return "", imported, fmt.Errorf("unknown key %q, expected clusters or keepers", key)
		}
	}

	return envName, imported, nil
}

func parseClickHouseImportNames(key, list string) ([]string, error) {
	names := strings.Split(list, ",")
	for i, name := range names {
		if name == "" {
			return nil, fmt.Errorf("%s has an empty name", key)
		}
		if slices.Contains(names[:i], name) {
			return nil, fmt.Errorf("%s lists %q more than once", key, name)
		}
	}
	return names, nil
}

func ClickHouseImportID(envName string, clusters, keepers []string) string {
	var entries []string
	if len(clusters) > 0 {
		entries = append(entries, "clusters="+strings.Join(slices.Sorted(slices.Values(clusters)), ","))
	}
	if len(keepers) > 0 {
		entries = append(entries, "keepers="+strings.Join(slices.Sorted(slices.Values(keepers)), ","))
	}
	if len(entries) == 0 {
		return envName
	}
	return envName + ":" + strings.Join(entries, ";")
}

func SetClickHouseImport(ctx context.Context, private privateSetter, imported ClickHouseImport) diag.Diagnostics {
	if imported.IsEmpty() {
		return nil
	}
	value, err := json.Marshal(imported)
	if err != nil {
		var diags diag.Diagnostics
		diags.AddError("Unable to Record Imported ClickHouse Entries", err.Error())
		return diags
	}
	return private.SetKey(ctx, clickHouseImportKey, value)
}

func GetClickHouseImport(ctx context.Context, private privateGetter) (ClickHouseImport, diag.Diagnostics) {
	var imported ClickHouseImport
	value, diags := private.GetKey(ctx, clickHouseImportKey)
	if diags.HasError() || len(value) == 0 {
		return imported, diags
	}
	if err := json.Unmarshal(value, &imported); err != nil {
		diags.AddError("Unable to Read Imported ClickHouse Entries", err.Error())
	}
	return imported, diags
}

func ClearClickHouseImport(ctx context.Context, private privateSetter) diag.Diagnostics {
	return private.SetKey(ctx, clickHouseImportKey, nil)
}

// The read keeps only entries already in state, so listing a name there is what makes import take it over.
func SeedClickHouseImport[M any](owned map[string]M, names []string) map[string]M {
	if len(names) == 0 {
		return owned
	}
	if owned == nil {
		owned = make(map[string]M, len(names))
	}
	for _, name := range names {
		if _, ok := owned[name]; !ok {
			var zero M
			owned[name] = zero
		}
	}
	return owned
}

// A mistyped name would otherwise leave that entry silently unmanaged.
func ValidateClickHouseImport(envName string, imported ClickHouseImport, clusters, keepers []string) diag.Diagnostics {
	var diags diag.Diagnostics
	for _, name := range imported.Clusters {
		if !slices.Contains(clusters, name) {
			diags.AddAttributeError(path.Root("clickhouse_clusters"), "ClickHouse Cluster Not Found",
				fmt.Sprintf("The import ID lists cluster %q, but env %s has no cluster with that name.", name, envName))
		}
	}
	for _, name := range imported.Keepers {
		if !slices.Contains(keepers, name) {
			diags.AddAttributeError(path.Root("clickhouse_keepers"), "ClickHouse Keeper Not Found",
				fmt.Sprintf("The import ID lists Keeper %q, but env %s has no Keeper with that name.", name, envName))
		}
	}
	return diags
}
