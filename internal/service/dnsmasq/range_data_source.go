package dnsmasq

import (
	"context"
	"fmt"

	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigure = &rangeDataSource{}

func newRangeDataSource() datasource.DataSource { return &rangeDataSource{} }

type rangeDataSource struct{ dhcpDataSourceBase }

func (d *rangeDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dnsmasq_range"
}

func (d *rangeDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = tools.DataSourceSchemaFromResource(rangeResourceSchema(), "id")
}

func (d *rangeDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var id types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, idPath, &id)...)
	if resp.Diagnostics.HasError() {
		return
	}
	obj, err := d.client.Dnsmasq().GetRange(ctx, id.ValueString())
	if err == nil && obj == nil {
		err = fmt.Errorf("not found")
	}
	var model *rangeResourceModel
	if err == nil {
		model, err = convertRangeStructToSchema(obj)
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read dnsmasq DHCP range %s, got error: %s", id.ValueString(), err))
		return
	}
	model.Id = id
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}
