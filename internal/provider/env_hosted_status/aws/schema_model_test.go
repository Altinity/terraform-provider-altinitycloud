package hosted_env_status

import (
	"testing"

	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/schematest"
)

func TestAWSEnvHostedStatusDataSourceModelMatchesSchema(t *testing.T) {
	schematest.AssertDataSourceModelMatchesSchema(t, &AWSEnvHostedStatusDataSource{}, &AWSEnvHostedStatusModel{})
}
