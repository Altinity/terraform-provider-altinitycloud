package testutil

import (
	"context"
	"fmt"
	"testing"

	"github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// EnvDataSource is the subset of datasource.DataSource the empty-spec assertion drives.
type EnvDataSource interface {
	Schema(context.Context, datasource.SchemaRequest, *datasource.SchemaResponse)
	Read(context.Context, datasource.ReadRequest, *datasource.ReadResponse)
}

// EmptySpecEnvClient replies with an env whose spec has every feature disabled and every collection empty.
func EmptySpecEnvClient(t *testing.T, envField string) *client.Client {
	t.Helper()

	return newClient(t, func(string) string {
		return fmt.Sprintf(`{"data":{%q:{"name":"env","specRevision":1,"spec":{}}}}`, envField)
	})
}

// AssertDataSourceExposesEmptySpec requires disabled blocks and empty collections to reach state as values, not null.
func AssertDataSourceExposesEmptySpec(t *testing.T, d EnvDataSource) {
	t.Helper()
	ctx := context.Background()

	sresp := &datasource.SchemaResponse{}
	d.Schema(ctx, datasource.SchemaRequest{}, sresp)

	config := rawObject(t, sresp.Schema.Type().TerraformType(ctx), map[string]interface{}{"name": "env"})

	resp := &datasource.ReadResponse{State: tfsdk.State{Schema: sresp.Schema}}
	d.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: sresp.Schema, Raw: config}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read errored: %v", resp.Diagnostics.Errors())
	}

	state := map[string]tftypes.Value{}
	if err := resp.State.Raw.As(&state); err != nil {
		t.Fatal(err)
	}

	for _, block := range []string{"metrics_endpoint", "datadog"} {
		attrs := map[string]tftypes.Value{}
		if state[block].IsNull() {
			t.Errorf("%s is null, expected a disabled block", block)
			continue
		}
		if err := state[block].As(&attrs); err != nil {
			t.Fatal(err)
		}

		var enabled bool
		if err := attrs["enabled"].As(&enabled); err != nil || enabled {
			t.Errorf("%s.enabled: expected false, got %v (err %v)", block, attrs["enabled"], err)
		}
	}

	collections := 0
	for name, value := range state {
		if !value.Type().Is(tftypes.List{}) && !value.Type().Is(tftypes.Set{}) {
			continue
		}

		collections++
		if value.IsNull() {
			t.Errorf("%s is null, expected an empty collection", name)
		}
	}
	if collections == 0 {
		t.Fatal("no collection attributes found in state")
	}
}
