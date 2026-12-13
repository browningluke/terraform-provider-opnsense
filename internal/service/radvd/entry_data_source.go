package radvd

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &entryDataSource{}
var _ datasource.DataSourceWithConfigure = &entryDataSource{}

func newEntryDataSource() datasource.DataSource {
	return &entryDataSource{}
}

// entryDataSource defines the data source implementation.
type entryDataSource struct {
	client opnsense.Client
}

func (d *entryDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_radvd_entry"
}

func (d *entryDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = entryDataSourceSchema()
}

func (d *entryDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *entryDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data *entryResourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	iface := data.Interface.ValueString()
	id, err := findEntryByInterface(ctx, d.client, iface)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to look up the radvd entry of interface %q, got error: %s", iface, err))
		return
	}
	if id == "" {
		resp.Diagnostics.AddError("radvd Entry Not Found",
			fmt.Sprintf("Interface %q has no router advertisement entry.", iface))
		return
	}

	resourceStruct, err := d.client.Radvd().GetEntry(ctx, id)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read radvd entry, got error: %s", err))
		return
	}

	resourceModel, err := convertEntryStructToSchema(resourceStruct)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read radvd entry, got error: %s", err))
		return
	}

	resourceModel.Id = types.StringValue(id)

	resp.Diagnostics.Append(resp.State.Set(ctx, &resourceModel)...)
}
