package kea

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

var _ datasource.DataSource = &ctrlAgentDataSource{}
var _ datasource.DataSourceWithConfigure = &ctrlAgentDataSource{}

func newCtrlAgentDataSource() datasource.DataSource {
	return &ctrlAgentDataSource{}
}

type ctrlAgentDataSource struct {
	client opnsense.Client
}

func (d *ctrlAgentDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kea_control_agent"
}

func (d *ctrlAgentDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = tools.DataSourceSchemaFromResource(ctrlAgentResourceSchema())
}

func (d *ctrlAgentDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *ctrlAgentDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	result, err := d.client.Kea().CtrlAgentGet(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read Kea control agent settings, got error: %s", err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, convertCtrlAgentStructToSchema(&result.Ctrlagent.General))...)
}
