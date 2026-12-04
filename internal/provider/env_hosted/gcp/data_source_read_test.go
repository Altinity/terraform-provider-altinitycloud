package hosted_env

import (
	"testing"

	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/testutil"
)

func TestGCPHostedDataSourceExposesEmptySpec(t *testing.T) {
	d := &GCPEnvHostedDataSource{}
	d.Client = testutil.EmptySpecEnvClient(t, "gcpEnvHosted")
	testutil.AssertDataSourceExposesEmptySpec(t, d)
}
