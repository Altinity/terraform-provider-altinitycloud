package env

import (
	"context"
	"testing"

	"github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
)

func TestAzureEnvModel_RoundTripsAKSSettings(t *testing.T) {
	spec := &client.AzureEnvSpecFragment{
		AksSupportPolicy: client.AKSSupportPolicyExtended,
		AksSKUTier:       client.AKSSKUTierPremium,
	}

	var model AzureEnvModel
	if diags := model.toModel(client.GetAzureEnv_AzureEnv{Spec: spec}); diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	create, update, diags := model.toSDK(context.Background())
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	if create.Spec.AksSupportPolicy == nil || *create.Spec.AksSupportPolicy != client.AKSSupportPolicyExtended {
		t.Errorf("create aks support policy = %v, want EXTENDED", create.Spec.AksSupportPolicy)
	}
	if create.Spec.AksSKUTier == nil || *create.Spec.AksSKUTier != client.AKSSKUTierPremium {
		t.Errorf("create aks sku tier = %v, want PREMIUM", create.Spec.AksSKUTier)
	}
	if update.Spec.AksSupportPolicy == nil || *update.Spec.AksSupportPolicy != "EXTENDED" {
		t.Errorf("update aks support policy = %v, want EXTENDED", update.Spec.AksSupportPolicy)
	}
	if update.Spec.AksSKUTier == nil || *update.Spec.AksSKUTier != "PREMIUM" {
		t.Errorf("update aks sku tier = %v, want PREMIUM", update.Spec.AksSKUTier)
	}
}
