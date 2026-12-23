package interfaces

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &globalSettingsDataSource{}
var _ datasource.DataSourceWithConfigure = &globalSettingsDataSource{}

func newGlobalSettingsDataSource() datasource.DataSource {
	return &globalSettingsDataSource{}
}

type globalSettingsDataSource struct {
	client opnsense.Client
}

func (d *globalSettingsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_interfaces_settings"
}

func (d *globalSettingsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = globalSettingsDataSourceSchema()
}

func (d *globalSettingsDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *globalSettingsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	settings, err := d.client.Interfaces().SettingsGet(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read interfaces settings, got error: %s", err))
		return
	}

	model := convertGlobalSettingsStructToSchema(&settings.Settings)

	tflog.Trace(ctx, "read interfaces settings data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
