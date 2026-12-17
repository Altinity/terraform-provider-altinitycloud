package validators

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestIPv4AddressOrCIDRValidator(t *testing.T) {
	t.Parallel()

	tests := map[string]bool{
		"203.0.113.7":     false,
		"203.0.113.0/24":  false,
		"203.0.113.7/24":  false,
		"0.0.0.0/0":       false,
		"2001:db8::1":     true,
		"2001:db8::/32":   true,
		"203.0.113.0/33":  true,
		"203.0.113.256":   true,
		"example.com":     true,
		"":                true,
		"203.0.113.0/24 ": true,
	}

	for value, expectErr := range tests {
		t.Run(value, func(t *testing.T) {
			t.Parallel()
			resp := &validator.StringResponse{}
			IPv4AddressOrCIDR().ValidateString(context.Background(), validator.StringRequest{
				Path:        path.Root("test"),
				ConfigValue: types.StringValue(value),
			}, resp)
			if resp.Diagnostics.HasError() != expectErr {
				t.Errorf("%q: expected error %v, got %v", value, expectErr, resp.Diagnostics)
			}
		})
	}
}
