package env

import (
	"testing"

	"github.com/Yamashou/gqlgenc/clientv2"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestClickHouseConnectionToSDK(t *testing.T) {
	set := func(values ...string) types.Set {
		elements := make([]attr.Value, 0, len(values))
		for _, v := range values {
			elements = append(elements, types.StringValue(v))
		}
		return types.SetValueMust(types.StringType, elements)
	}
	tests := map[string]struct {
		model *ClickHouseConnectionModel
		want  string
	}{
		"empty ranges are sent to clear them": {
			model: &ClickHouseConnectionModel{SourceIPRanges: set(), PublicEndpointEnabled: types.BoolValue(true), ZoneAwarenessEnabled: types.BoolValue(true)},
			want:  `{"publicEndpointEnabled":true,"sourceIPRanges":[],"zoneAwarenessEnabled":true}`,
		},
		"ranges are sorted": {
			model: &ClickHouseConnectionModel{SourceIPRanges: set("203.0.113.0/24", "198.51.100.7"), PublicEndpointEnabled: types.BoolValue(false), ZoneAwarenessEnabled: types.BoolValue(false)},
			want:  `{"publicEndpointEnabled":false,"sourceIPRanges":["198.51.100.7","203.0.113.0/24"],"zoneAwarenessEnabled":false}`,
		},
		"omitted connection": {want: `null`},
		"all unknown values defer to the API": {
			model: &ClickHouseConnectionModel{SourceIPRanges: types.SetUnknown(types.StringType), PublicEndpointEnabled: types.BoolUnknown(), ZoneAwarenessEnabled: types.BoolUnknown()},
			want:  `null`,
		},
		"only the public endpoint is set": {
			model: &ClickHouseConnectionModel{SourceIPRanges: types.SetUnknown(types.StringType), PublicEndpointEnabled: types.BoolValue(false), ZoneAwarenessEnabled: types.BoolNull()},
			want:  `{"publicEndpointEnabled":false,"sourceIPRanges":null}`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			input, diags := ClickHouseConnectionToSDK(t.Context(), tt.model)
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

func TestClickHouseConnectionRejectsUnresolvedRange(t *testing.T) {
	model := &ClickHouseConnectionModel{SourceIPRanges: types.SetValueMust(types.StringType, []attr.Value{types.StringUnknown()})}
	if input, diags := ClickHouseConnectionToSDK(t.Context(), model); !diags.HasError() || input != nil {
		t.Errorf("expected a conversion error, got %#v / %v", input, diags)
	}
}
