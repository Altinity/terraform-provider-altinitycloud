package env

import (
	"testing"

	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/testutil"
)

func TestK8SValidateConfigUnknownNestedAttrs(t *testing.T) {
	testutil.AssertValidateConfigToleratesUnknown(t, &K8SEnvResource{}, "logs")
}
