package hosted_env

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
	_ datasource.DataSource              = &GCPEnvHostedDataSource{}
	_ datasource.DataSourceWithConfigure = &GCPEnvHostedDataSource{}
)

func NewGCPEnvHostedDataSource() datasource.DataSource {
	return &GCPEnvHostedDataSource{}
}

type GCPEnvHostedDataSource struct {
	common.EnvDataSourceBase
}

func (d *GCPEnvHostedDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_env_gcp_hosted"
}

func (d *GCPEnvHostedDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	tflog.Trace(ctx, "reading hosted gcp env data source")

	var data GCPEnvHostedDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	envName := data.Name.ValueString()
	apiResp, err := d.Client.GetGCPEnvHosted(ctx, envName)
	if err != nil {
		clientsupport.AddClientError(&resp.Diagnostics, fmt.Sprintf("Unable to read env %s, got error: %s", envName, client.FormatError(err, envName)))
		return
	}

	if apiResp.GCPEnvHosted == nil {
		clientsupport.AddClientError(&resp.Diagnostics, fmt.Sprintf("Environment %s was not found", envName))
		return
	}

	resp.Diagnostics.Append(data.applySpec(ctx, apiResp.GCPEnvHosted.Name, apiResp.GCPEnvHosted.Spec, apiResp.GCPEnvHosted.SpecRevision)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Data sources are read-only, so expose optional lists exactly as returned.
	customDomains, diags := common.ListToModel(apiResp.GCPEnvHosted.Spec.CustomDomains)
	resp.Diagnostics.Append(diags...)
	data.CustomDomains = customDomains
	consumers, diags := common.ListToModel(apiResp.GCPEnvHosted.Spec.PrivateServiceConsumers)
	resp.Diagnostics.Append(diags...)
	data.PrivateServiceConsumers = consumers
	// A data source reports the environment as it is, ownership filter skipped.
	data.ClickHouseClusters, diags = clickHouseClustersToDataSourceModel(apiResp.GCPEnvHosted.Spec.ClickHouseClusters)
	resp.Diagnostics.Append(diags...)
	data.ClickHouseKeepers = clickHouseKeepersToDataSourceModel(apiResp.GCPEnvHosted.Spec.ClickHouseKeepers)
	data.Id = data.Name

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
