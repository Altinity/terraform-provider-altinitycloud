package hosted_env

import (
	"testing"

	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/schematest"
)

func TestGCPHostedResourceModelMatchesSchema(t *testing.T) {
	schematest.AssertResourceModelMatchesSchema(t, &GCPEnvHostedResource{}, &GCPEnvHostedResourceModel{})
}

func TestGCPHostedDataSourceModelMatchesSchema(t *testing.T) {
	schematest.AssertDataSourceModelMatchesSchema(t, &GCPEnvHostedDataSource{}, &GCPEnvHostedDataSourceModel{})
}
