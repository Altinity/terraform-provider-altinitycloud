package env

import (
	"testing"

	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/testutil"
)

func TestAzureValidateConfigUnknownNestedAttrs(t *testing.T) {
	testutil.AssertValidateConfigToleratesUnknown(t, &AzureEnvResource{}, "load_balancers")
}
