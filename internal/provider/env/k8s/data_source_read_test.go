package env

import (
	"testing"

	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/testutil"
)

func TestK8SDataSourceExposesEmptySpec(t *testing.T) {
	d := &K8SEnvDataSource{}
	d.Client = testutil.EmptySpecEnvClient(t, "k8sEnv")
	testutil.AssertDataSourceExposesEmptySpec(t, d)
}
