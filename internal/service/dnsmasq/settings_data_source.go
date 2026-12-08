package dnsmasq

import (
	"context"
	"fmt"

	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

var _ datasource.DataSourceWithConfigure = &settingsDataSource{}

func newSettingsDataSource() datasource.DataSource { return &settingsDataSource{} }

type settingsDataSource struct{ dhcpDataSourceBase }

func (d *settingsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dnsmasq_settings"
}

func (d *settingsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = tools.DataSourceSchemaFromResource(settingsResourceSchema())
}

func (d *settingsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	result, err := d.client.Dnsmasq().GeneralSettingsGet(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read dnsmasq settings, got error: %s", err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, convertSettingsStructToSchema(&result.Dnsmasq))...)
}
