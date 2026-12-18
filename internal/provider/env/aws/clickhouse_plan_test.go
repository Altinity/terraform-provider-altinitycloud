package env_test

import (
	"fmt"
	"testing"

	aws "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/aws"
	common "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/common"
	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/test"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/stretchr/testify/require"
)

func TestClickHouseConnectivityPlan(t *testing.T) {
	ctx := t.Context()
	server, err := test.TestAccProtoV6ProviderFactories["altinitycloud"]()
	require.NoError(t, err)
	var schema resource.SchemaResponse
	(&aws.AWSEnvResource{}).Schema(ctx, resource.SchemaRequest{}, &schema)
	connectivity := path.Root("clickhouse_clusters").AtMapKey("ch").AtName("connectivity")
	env := func(value string) *tfprotov6.DynamicValue {
		return &tfprotov6.DynamicValue{JSON: fmt.Appendf(nil, `{"name":"env","clickhouse_clusters":{"ch":{"node_type":"m6i.large","connectivity":%s}}}`, value)}
	}
	plan := func(prior *tfprotov6.DynamicValue, config string) common.ClickHouseConnectivityModel {
		t.Helper()
		resp, err := server.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
			TypeName: RESOURCE_NAME, PriorState: prior, Config: env(config), ProposedNewState: env(config),
		})
		require.NoError(t, err)
		require.Empty(t, resp.Diagnostics)
		raw, err := resp.PlannedState.Unmarshal(schema.Schema.Type().TerraformType(ctx))
		require.NoError(t, err)
		planned := tfsdk.Plan{Schema: schema.Schema, Raw: raw}
		var got common.ClickHouseConnectivityModel
		require.Empty(t, planned.GetAttribute(ctx, connectivity, &got))
		return got
	}

	noState := &tfprotov6.DynamicValue{JSON: []byte("null")}
	created := plan(noState, "null")
	require.True(t, created.SourceIPRanges.IsUnknown())
	require.True(t, created.HostnameAliases.IsUnknown())

	alias := types.SetValueMust(types.StringType, []attr.Value{types.StringValue("alias")})
	partial := plan(noState, `{"hostname_aliases":["alias"]}`)
	require.True(t, partial.SourceIPRanges.IsUnknown())
	require.Equal(t, alias, partial.HostnameAliases)

	prior := env(`{"source_ip_ranges":["192.0.2.0/24"],"hostname_aliases":["alias"]}`)
	want := common.ClickHouseConnectivityModel{
		SourceIPRanges:  types.SetValueMust(types.StringType, []attr.Value{types.StringValue("192.0.2.0/24")}),
		HostnameAliases: alias,
	}
	require.Equal(t, want, plan(prior, "null"))
	require.Equal(t, want, plan(prior, `{}`))
	empty := types.SetValueMust(types.StringType, []attr.Value{})
	cleared := want
	cleared.SourceIPRanges = empty
	require.Equal(t, cleared, plan(prior, `{"source_ip_ranges":[]}`))
	noAliases := want
	noAliases.HostnameAliases = empty
	require.Equal(t, noAliases, plan(prior, `{"hostname_aliases":[]}`))
}
