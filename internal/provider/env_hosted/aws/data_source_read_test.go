package hosted_env

import (
	"testing"

	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/testutil"
)

func TestAWSHostedDataSourceExposesEmptySpec(t *testing.T) {
	d := &AWSEnvHostedDataSource{}
	d.Client = testutil.EmptySpecEnvClient(t, "awsEnvHosted")
	testutil.AssertDataSourceExposesEmptySpec(t, d)
}
