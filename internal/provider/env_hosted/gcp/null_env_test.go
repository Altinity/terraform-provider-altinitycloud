package hosted_env

import (
	"testing"

	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/testutil"
	"github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
)

func newGCPHostedResource(c *client.Client) *GCPEnvHostedResource {
	r := &GCPEnvHostedResource{}
	r.Client = c
	return r
}

func TestGCPHostedReadRemovesNullEnv(t *testing.T) {
	testutil.AssertReadRemovesNullEnv(t, newGCPHostedResource(testutil.NullEnvClient(t, "gcpEnvHosted")))
}

func TestGCPHostedDeleteAcceptsNullEnv(t *testing.T) {
	testutil.AssertDeleteSucceeds(t, newGCPHostedResource(testutil.NullEnvClient(t, "gcpEnvHosted")), false)
}

func TestGCPHostedDeleteAcceptsVanishingEnv(t *testing.T) {
	testutil.AssertDeleteSucceeds(t, newGCPHostedResource(testutil.VanishingEnvClient(t, "gcpEnvHosted", "deleteGCPEnvHosted")), true)
}

func TestGCPHostedDeleteLocksLiveEnv(t *testing.T) {
	testutil.AssertDeleteLocked(t, newGCPHostedResource(testutil.VanishingEnvClient(t, "gcpEnvHosted", "deleteGCPEnvHosted")))
}
