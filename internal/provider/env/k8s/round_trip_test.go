package env

import (
	"context"
	"reflect"
	"testing"

	"github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
)

func TestK8SEnvModel_RoundTripsMetricsEndpointAndDatadog(t *testing.T) {
	spec := client.K8SEnvSpecFragment{
		MetricsEndpoint: client.K8SEnvSpecFragment_MetricsEndpoint{Enabled: true, SourceIPRanges: []string{"10.0.0.0/8"}},
		Datadog:         client.K8SEnvSpecFragment_Datadog{Enabled: true, Domain: "datadoghq.eu", LogsEnabled: true, MetricsEnabled: true},
	}

	var model K8SEnvModel
	if diags := model.toModel("dummy", 1, spec); diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	_, update, diags := model.toSDK(context.Background())
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	yes, domain := true, "datadoghq.eu"
	wantMetrics := &client.MetricsEndpointSpecInput{Enabled: &yes, SourceIPRanges: []string{"10.0.0.0/8"}}
	if !reflect.DeepEqual(update.Spec.MetricsEndpoint, wantMetrics) {
		t.Errorf("metrics endpoint = %+v, want %+v", update.Spec.MetricsEndpoint, wantMetrics)
	}
	wantDatadog := &client.DatadogSpecInput{Enabled: &yes, Domain: &domain, LogsEnabled: &yes, MetricsEnabled: &yes}
	if !reflect.DeepEqual(update.Spec.Datadog, wantDatadog) {
		t.Errorf("datadog = %+v, want %+v", update.Spec.Datadog, wantDatadog)
	}
}

func TestK8SEnvModel_DisabledMetricsEndpointAndDatadogStayNull(t *testing.T) {
	var model K8SEnvModel
	if diags := model.toModel("dummy", 1, client.K8SEnvSpecFragment{}); diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if model.MetricsEndpoint != nil {
		t.Errorf("metrics endpoint = %+v, want nil", model.MetricsEndpoint)
	}
	if model.Datadog != nil {
		t.Errorf("datadog = %+v, want nil", model.Datadog)
	}
}
