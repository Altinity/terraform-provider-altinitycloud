package env

import (
	"testing"

	"github.com/Yamashou/gqlgenc/clientv2"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestClickHouseConnectivityToSDK(t *testing.T) {
	set := func(values ...string) types.Set {
		elements := make([]attr.Value, 0, len(values))
		for _, v := range values {
			elements = append(elements, types.StringValue(v))
		}
		return types.SetValueMust(types.StringType, elements)
	}
	tests := map[string]struct {
		model *ClickHouseConnectivityModel
		want  string
	}{
		"empty lists are sent to clear them": {
			model: &ClickHouseConnectivityModel{SourceIPRanges: set(), HostnameAliases: set()},
			want:  `{"hostnameAliases":[],"sourceIPRanges":[]}`,
		},
		"values are sorted": {
			model: &ClickHouseConnectivityModel{SourceIPRanges: set("203.0.113.0/24", "198.51.100.7"), HostnameAliases: set("b", "a")},
			want:  `{"hostnameAliases":["a","b"],"sourceIPRanges":["198.51.100.7","203.0.113.0/24"]}`,
		},
		"omitted connectivity": {want: `null`},
		"all unknown values defer to the API": {
			model: &ClickHouseConnectivityModel{SourceIPRanges: types.SetUnknown(types.StringType), HostnameAliases: types.SetUnknown(types.StringType)},
			want:  `null`,
		},
		"only the aliases are set": {
			model: &ClickHouseConnectivityModel{SourceIPRanges: types.SetUnknown(types.StringType), HostnameAliases: set("alias")},
			want:  `{"hostnameAliases":["alias"],"sourceIPRanges":null}`,
		},
		"null aliases keep the current ones": {
			model: &ClickHouseConnectivityModel{SourceIPRanges: set("198.51.100.7"), HostnameAliases: types.SetNull(types.StringType)},
			want:  `{"hostnameAliases":null,"sourceIPRanges":["198.51.100.7"]}`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			input, diags := ClickHouseConnectivityToSDK(t.Context(), tt.model)
			if diags.HasError() {
				t.Fatalf("unexpected diags: %v", diags)
			}
			got, err := clientv2.MarshalJSON(t.Context(), input)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}

func TestClickHouseConnectivityRejectsUnresolvedRange(t *testing.T) {
	model := &ClickHouseConnectivityModel{SourceIPRanges: types.SetValueMust(types.StringType, []attr.Value{types.StringUnknown()})}
	if input, diags := ClickHouseConnectivityToSDK(t.Context(), model); !diags.HasError() || input != nil {
		t.Errorf("expected a conversion error, got %#v / %v", input, diags)
	}
}
