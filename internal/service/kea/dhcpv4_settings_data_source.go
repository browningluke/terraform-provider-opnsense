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
var _ datasource.DataSource = &dhcpv4SettingsDataSource{}
var _ datasource.DataSourceWithConfigure = &dhcpv4SettingsDataSource{}

func newDhcpv4SettingsDataSource() datasource.DataSource {
	return &dhcpv4SettingsDataSource{}
}

type dhcpv4SettingsDataSource struct {
	client opnsense.Client
}

func (d *dhcpv4SettingsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kea_dhcpv4_settings"
}

func (d *dhcpv4SettingsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dhcpv4SettingsDataSourceSchema()
}

func (d *dhcpv4SettingsDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *dhcpv4SettingsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	settings, err := d.client.Kea().SettingsDHCPv4Get(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read kea dhcpv4 settings, got error: %s", err))
		return
	}

	model := convertDhcpv4SettingsStructToSchema(&settings.DHCPv4)

	tflog.Trace(ctx, "read kea dhcpv4 settings data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
