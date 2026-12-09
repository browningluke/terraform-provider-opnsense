package core

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

var _ datasource.DataSource = &hasyncDataSource{}
var _ datasource.DataSourceWithConfigure = &hasyncDataSource{}

func newHasyncDataSource() datasource.DataSource {
	return &hasyncDataSource{}
}

type hasyncDataSource struct {
	client opnsense.Client
}

func (d *hasyncDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_high_availability"
}

func (d *hasyncDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = hasyncDataSourceSchema()
}

func (d *hasyncDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	apiClient, ok := req.ProviderData.(*api.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *api.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData))
		return
	}
	d.client = opnsense.NewClient(apiClient)
}

func (d *hasyncDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	result, err := d.client.Core().HasyncGet(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read HA sync settings, got error: %s", err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &convertHasyncStructToSchema(&result.Hasync).hasyncDataSourceModel)...)
}
