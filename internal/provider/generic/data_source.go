package generic

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

type GenericDataSource[OpnSenseType any, TerraformSchema any] struct {
	Definition Definition[OpnSenseType, TerraformSchema]
	Client     opnsense.Client
}

func (d *GenericDataSource[OpnSenseType, TerraformSchema]) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = buildTerraformTypeName(req.ProviderTypeName, d.Definition)
}

func (d *GenericDataSource[OpnSenseType, TerraformSchema]) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = d.Definition.DataSourceSchema
}

func (d *GenericDataSource[OpnSenseType, TerraformSchema]) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	client, err := configureClient(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", err.Error())
		return
	}

	d.Client = client
}

func (d *GenericDataSource[OpnSenseType, TerraformSchema]) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data *TerraformSchema

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// A data source that finds nothing is an error, not an empty result.
	model, err := readResource(ctx, d.Client, d.Definition, data)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read '%s' from '%s', got error: %s", d.Definition.TypeName, d.Definition.ServiceName, err))
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
