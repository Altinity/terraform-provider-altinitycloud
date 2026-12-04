package env

import (
	"testing"

	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/testutil"
)

func TestAWSDataSourceExposesEmptySpec(t *testing.T) {
	d := &AWSEnvDataSource{}
	d.Client = testutil.EmptySpecEnvClient(t, "awsEnv")
	testutil.AssertDataSourceExposesEmptySpec(t, d)
}
