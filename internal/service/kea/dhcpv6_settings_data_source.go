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
var _ datasource.DataSource = &dhcpv6SettingsDataSource{}
var _ datasource.DataSourceWithConfigure = &dhcpv6SettingsDataSource{}

func newDhcpv6SettingsDataSource() datasource.DataSource {
	return &dhcpv6SettingsDataSource{}
}

type dhcpv6SettingsDataSource struct {
	client opnsense.Client
}

func (d *dhcpv6SettingsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kea_dhcpv6_settings"
}

func (d *dhcpv6SettingsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dhcpv6SettingsDataSourceSchema()
}

func (d *dhcpv6SettingsDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *dhcpv6SettingsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	settings, err := d.client.Kea().SettingsDHCPv6Get(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read kea dhcpv6 settings, got error: %s", err))
		return
	}

	model := convertDhcpv6SettingsStructToSchema(&settings.DHCPv6)

	tflog.Trace(ctx, "read kea dhcpv6 settings data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
