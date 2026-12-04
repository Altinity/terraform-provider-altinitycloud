package env

import (
	"testing"

	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/testutil"
)

func TestAzureDataSourceExposesEmptySpec(t *testing.T) {
	d := &AzureEnvDataSource{}
	d.Client = testutil.EmptySpecEnvClient(t, "azureEnv")
	testutil.AssertDataSourceExposesEmptySpec(t, d)
}
