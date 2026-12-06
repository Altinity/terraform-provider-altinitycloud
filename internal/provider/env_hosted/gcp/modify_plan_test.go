package hosted_env

import (
	"testing"

	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/testutil"
)

func TestHostedGCPModifyPlanSpecRevision(t *testing.T) {
	testutil.AssertModifyPlanSpecRevisionWithAttr(t, &GCPEnvHostedResource{}, "region")
}
