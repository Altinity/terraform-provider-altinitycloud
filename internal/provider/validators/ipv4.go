package validators

import (
	"context"
	"fmt"
	"net/netip"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

type ipv4AddressOrCIDRValidator struct{}

func IPv4AddressOrCIDR() validator.String {
	return ipv4AddressOrCIDRValidator{}
}

func (v ipv4AddressOrCIDRValidator) Description(_ context.Context) string {
	return "must be an IPv4 address or CIDR"
}

func (v ipv4AddressOrCIDRValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v ipv4AddressOrCIDRValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	value := req.ConfigValue.ValueString()
	if addr, err := netip.ParseAddr(value); err == nil && addr.Is4() {
		return
	}
	if prefix, err := netip.ParsePrefix(value); err == nil && prefix.Addr().Is4() {
		return
	}
	resp.Diagnostics.AddAttributeError(req.Path, "Invalid IPv4 Address or CIDR", fmt.Sprintf("%q is not an IPv4 address or CIDR.", value))
}
