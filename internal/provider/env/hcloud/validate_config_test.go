package env

import (
	"testing"

	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/testutil"
)

func TestHCloudValidateConfigUnknownNestedAttrs(t *testing.T) {
	testutil.AssertValidateConfigToleratesUnknown(t, &HCloudEnvResource{}, "load_balancers")
}
