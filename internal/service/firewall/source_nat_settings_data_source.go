package firewall

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &sourceNatSettingsDataSource{}
var _ datasource.DataSourceWithConfigure = &sourceNatSettingsDataSource{}

func newSourceNatSettingsDataSource() datasource.DataSource {
	return &sourceNatSettingsDataSource{}
}

type sourceNatSettingsDataSource struct {
	client opnsense.Client
}

func (d *sourceNatSettingsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_firewall_source_nat_settings"
}

func (d *sourceNatSettingsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = sourceNatSettingsDataSourceSchema()
}

func (d *sourceNatSettingsDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	apiClient, ok := req.ProviderData.(*api.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *api.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	d.client = opnsense.NewClient(apiClient)
}

func (d *sourceNatSettingsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	settings, err := d.client.Firewall().SourceNatGet(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read firewall source nat settings, got error: %s", err))
		return
	}

	model := convertSourceNatSettingsStructToSchema(&settings.Filter)

	tflog.Trace(ctx, "read firewall source nat settings data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
