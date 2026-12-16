package kea

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &ddnsSettingsDataSource{}
var _ datasource.DataSourceWithConfigure = &ddnsSettingsDataSource{}

func newDdnsSettingsDataSource() datasource.DataSource {
	return &ddnsSettingsDataSource{}
}

type ddnsSettingsDataSource struct {
	client opnsense.Client
}

func (d *ddnsSettingsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kea_ddns_settings"
}

func (d *ddnsSettingsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ddnsSettingsDataSourceSchema()
}

func (d *ddnsSettingsDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *ddnsSettingsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	settings, err := d.client.Kea().SettingsDdnsGet(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read kea ddns settings, got error: %s", err))
		return
	}

	model := convertDdnsSettingsStructToSchema(&settings.Ddns)

	tflog.Trace(ctx, "read kea ddns settings data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
