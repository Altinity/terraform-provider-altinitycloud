package hosted_env

import (
	"testing"

	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/testutil"
)

func TestHostedGCPValidateConfigUnknownNestedAttrs(t *testing.T) {
	testutil.AssertValidateConfigToleratesUnknown(t, &GCPEnvHostedResource{}, "load_balancers")
}
