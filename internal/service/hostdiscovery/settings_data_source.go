package hostdiscovery

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &serviceSettingsDataSource{}
var _ datasource.DataSourceWithConfigure = &serviceSettingsDataSource{}

func newServiceSettingsDataSource() datasource.DataSource {
	return &serviceSettingsDataSource{}
}

type serviceSettingsDataSource struct {
	client opnsense.Client
}

func (d *serviceSettingsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_hostdiscovery_settings"
}

func (d *serviceSettingsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = serviceSettingsDataSourceSchema()
}

func (d *serviceSettingsDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *serviceSettingsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	settings, err := d.client.Hostdiscovery().SettingsGet(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read host discovery settings, got error: %s", err))
		return
	}

	model := convertServiceSettingsStructToSchema(&settings.Hostdiscovery)

	tflog.Trace(ctx, "read host discovery settings data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
