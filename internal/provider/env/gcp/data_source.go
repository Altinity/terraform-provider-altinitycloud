package env

import (
	"context"
	"fmt"

	clientsupport "github.com/altinity/terraform-provider-altinitycloud/internal/provider/common"
	common "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/common"
	"github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ datasource.DataSource              = &GCPEnvDataSource{}
	_ datasource.DataSourceWithConfigure = &GCPEnvDataSource{}
)

func NewGCPEnvDataSource() datasource.DataSource {
	return &GCPEnvDataSource{}
}

type GCPEnvDataSource struct {
	common.EnvDataSourceBase
}

func (d *GCPEnvDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_env_gcp"
}

func (d *GCPEnvDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	tflog.Trace(ctx, "reading gcp env data source")

	var data GCPEnvDataSourceModel
	diags := req.Config.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	envName := data.Name.ValueString()
	apiResp, err := d.Client.GetGCPEnv(ctx, envName)
	if err != nil {
		clientsupport.AddClientError(&resp.Diagnostics, fmt.Sprintf("Unable to read env %s, got error: %s", envName, client.FormatError(err, envName)))
		return
	}

	if apiResp.GCPEnv == nil {
		clientsupport.AddClientError(&resp.Diagnostics, fmt.Sprintf("Environment %s was not found", envName))
		return
	}

	diags = data.toModel(*apiResp.GCPEnv)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.CustomDomain, data.CustomDomains, diags = common.DataSourceCustomDomainsToModel(apiResp.GCPEnv.Spec.CustomDomain, apiResp.GCPEnv.Spec.CustomDomains)
	resp.Diagnostics.Append(diags...)
	data.PrivateServiceConsumers, diags = common.ListToModel(apiResp.GCPEnv.Spec.PrivateServiceConsumers)
	resp.Diagnostics.Append(diags...)
	// A data source reports the environment as it is, ownership filter skipped.
	data.ClickHouseClusters, diags = clickHouseClustersToDataSourceModel(apiResp.GCPEnv.Spec.ClickHouseClusters)
	resp.Diagnostics.Append(diags...)
	data.ClickHouseKeepers = clickHouseKeepersToDataSourceModel(apiResp.GCPEnv.Spec.ClickHouseKeepers)
	data.Id = data.Name

	diags = resp.State.Set(ctx, &data)
	resp.Diagnostics.Append(diags...)
}
