package env

import (
	"testing"

	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/testutil"
)

func TestHCloudDataSourceExposesEmptySpec(t *testing.T) {
	d := &HCloudEnvDataSource{}
	d.Client = testutil.EmptySpecEnvClient(t, "hcloudEnv")
	testutil.AssertDataSourceExposesEmptySpec(t, d)
}
