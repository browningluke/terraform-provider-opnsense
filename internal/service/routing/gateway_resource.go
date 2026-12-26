package routing

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/routing"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// gatewayDefinition is everything specific to opnsense_gateway: its schemas,
// conversions and API calls. The generic package supplies the Terraform
// lifecycle for both the resource and the data source.
var gatewayDefinition = generic.Definition[routing.Gateway, gatewayResourceModel]{
	ServiceName: "gateway",

	ResourceSchema:   gatewayResourceSchema(),
	DataSourceSchema: gatewayDataSourceSchema(),

	FromModel: convertGatewaySchemaToStruct,
	ToModel:   convertGatewayStructToSchema,

	GetID: func(m *gatewayResourceModel) types.String { return m.Id },
	SetID: func(m *gatewayResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, g *routing.Gateway) (string, error) {
		return c.Routing().AddGateway(ctx, g)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*routing.Gateway, error) {
		return c.Routing().GetGateway(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, g *routing.Gateway) error {
		return c.Routing().UpdateGateway(ctx, id, g)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Routing().DeleteGateway(ctx, id)
	},
}
