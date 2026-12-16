package env

import (
	"context"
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
	wire := func(c *ClickHouseConnectionModel) string {
		t.Helper()
		b, err := clientv2.MarshalJSON(context.Background(), ClickHouseConnectionToSDK(c))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return string(b)
	}

	if got := ClickHouseConnectionToSDK(nil); got != nil {
		t.Errorf("expected no connection for a nil model, got %#v", got)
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
		"unknown values keep the API's": {
			model: &ClickHouseConnectionModel{SourceIPRanges: types.SetUnknown(types.StringType), PublicEndpointEnabled: types.BoolUnknown(), ZoneAwarenessEnabled: types.BoolNull()},
			want:  `{"sourceIPRanges":null}`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := wire(tt.model); got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}

func TestClickHouseConnectionToModel(t *testing.T) {
	got := ClickHouseConnectionToModel(nil, true, false)
	if got.SourceIPRanges.IsNull() || len(got.SourceIPRanges.Elements()) != 0 {
		t.Errorf("expected no ranges to read as an empty set, got %v", got.SourceIPRanges)
	}
	if !got.PublicEndpointEnabled.ValueBool() || got.ZoneAwarenessEnabled.ValueBool() {
		t.Errorf("unexpected flags: %#v", got)
	}

	got = ClickHouseConnectionToModel([]string{"198.51.100.7", "203.0.113.0/24"}, true, true)
	if !got.SourceIPRanges.Equal(types.SetValueMust(types.StringType, []attr.Value{types.StringValue("203.0.113.0/24"), types.StringValue("198.51.100.7")})) {
		t.Errorf("unexpected ranges: %v", got.SourceIPRanges)
	}

	got = ClickHouseConnectionToModel([]string{"192.0.2.0/24", "192.0.2.0/24"}, true, true)
	if !got.SourceIPRanges.Equal(types.SetValueMust(types.StringType, []attr.Value{types.StringValue("192.0.2.0/24")})) {
		t.Errorf("expected duplicate ranges from the API to collapse, got %v", got.SourceIPRanges)
	}
}
