package env

import (
	"context"
	"reflect"
	"testing"

	common "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/common"
	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestGCPEnvModel_RoundTripsPrivateServiceConnections(t *testing.T) {
	alias := "svc"
	spec := &sdk.GCPEnvSpecFragment{
		PrivateServiceConnections: []*sdk.GCPEnvSpecFragment_PrivateServiceConnections{
			{Name: "a", Target: "projects/p/regions/us-central1/serviceAttachments/a", Alias: &alias},
			{Name: "b", Target: "projects/p/regions/us-central1/serviceAttachments/b"},
		},
	}

	var model GCPEnvModel
	if diags := model.toModel(sdk.GetGCPEnv_GCPEnv{Spec: spec}); diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	_, update, diags := model.toSDK(context.Background(), nil, common.ClickHouseNames{})
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	want := []*sdk.GCPEnvPrivateServiceConnectionSpecInput{
		{Name: "a", Target: "projects/p/regions/us-central1/serviceAttachments/a", Alias: &alias},
		{Name: "b", Target: "projects/p/regions/us-central1/serviceAttachments/b"},
	}
	if !reflect.DeepEqual(update.Spec.PrivateServiceConnections, want) {
		t.Errorf("private service connections = %v, want %v", update.Spec.PrivateServiceConnections, want)
	}
}

func TestGCPEnvModel_EmptyPrivateServiceConnectionsStayNull(t *testing.T) {
	spec := &sdk.GCPEnvSpecFragment{PrivateServiceConnections: []*sdk.GCPEnvSpecFragment_PrivateServiceConnections{}}

	var model GCPEnvModel
	if diags := model.toModel(sdk.GetGCPEnv_GCPEnv{Spec: spec}); diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if model.PrivateServiceConnections != nil {
		t.Errorf("private service connections = %#v, want nil", model.PrivateServiceConnections)
	}
}

// Reading back [] for an omitted attribute would show a change on every plan.
func TestGCPEnvModel_EmptyPrivateServiceConsumersEchoPrior(t *testing.T) {
	for name, prior := range map[string]types.List{"omitted": types.ListNull(types.StringType), "empty": stringList()} {
		t.Run(name, func(t *testing.T) {
			model := GCPEnvModel{PrivateServiceConsumers: prior}
			spec := &sdk.GCPEnvSpecFragment{PrivateServiceConsumers: []string{}}
			if diags := model.toModel(sdk.GetGCPEnv_GCPEnv{Spec: spec}); diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
			if !model.PrivateServiceConsumers.Equal(prior) {
				t.Errorf("private service consumers = %v, want %v", model.PrivateServiceConsumers, prior)
			}
		})
	}
}
