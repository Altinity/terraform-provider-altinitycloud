package env

import (
	"testing"

	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/testutil"
)

func TestGCPValidateConfigUnknownNestedAttrs(t *testing.T) {
	testutil.AssertValidateConfigToleratesUnknown(t, &GCPEnvResource{}, "load_balancers")
}
