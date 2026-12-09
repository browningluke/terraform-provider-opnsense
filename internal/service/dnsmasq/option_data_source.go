package dnsmasq

import (
	"context"
	"fmt"

	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigure = &optionDataSource{}

func newOptionDataSource() datasource.DataSource { return &optionDataSource{} }

type optionDataSource struct{ dhcpDataSourceBase }

func (d *optionDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dnsmasq_option"
}

func (d *optionDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = tools.DataSourceSchemaFromResource(optionResourceSchema(), "id")
}

func (d *optionDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var id types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, idPath, &id)...)
	if resp.Diagnostics.HasError() {
		return
	}
	obj, err := d.client.Dnsmasq().GetOption(ctx, id.ValueString())
	if err == nil && obj == nil {
		err = fmt.Errorf("not found")
	}
	var model *optionResourceModel
	if err == nil {
		model, err = convertOptionStructToSchema(obj)
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read dnsmasq DHCP option %s, got error: %s", id.ValueString(), err))
		return
	}
	model.Id = id
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}
