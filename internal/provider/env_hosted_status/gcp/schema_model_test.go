package hosted_env_status

import (
	"testing"

	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/schematest"
)

func TestGCPEnvHostedStatusDataSourceModelMatchesSchema(t *testing.T) {
	schematest.AssertDataSourceModelMatchesSchema(t, &GCPEnvHostedStatusDataSource{}, &GCPEnvHostedStatusModel{})
}
