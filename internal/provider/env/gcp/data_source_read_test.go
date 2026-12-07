package env

import (
	"testing"

	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/testutil"
)

func TestGCPDataSourceExposesEmptySpec(t *testing.T) {
	d := &GCPEnvDataSource{}
	d.Client = testutil.EmptySpecEnvClient(t, "gcpEnv")
	testutil.AssertDataSourceExposesEmptySpec(t, d)
}
