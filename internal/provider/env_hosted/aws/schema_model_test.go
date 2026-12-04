package hosted_env

import (
	"testing"

	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/schematest"
)

func TestAWSHostedResourceModelMatchesSchema(t *testing.T) {
	schematest.AssertResourceModelMatchesSchema(t, &AWSEnvHostedResource{}, &AWSEnvHostedResourceModel{})
}

func TestAWSHostedDataSourceModelMatchesSchema(t *testing.T) {
	schematest.AssertDataSourceModelMatchesSchema(t, &AWSEnvHostedDataSource{}, &AWSEnvHostedDataSourceModel{})
}
