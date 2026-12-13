package routing

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/errs"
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
		g, err := c.Routing().GetGateway(ctx, id)
		// get_gateway answers an unknown UUID with the model defaults; a stored gateway always has a name.
		if err == nil && g.Name == "" {
			return nil, errs.ErrNotFound
		}
		if err != nil || g.Interface != "" {
			return g, err
		}
		// get_gateway only offers enabled interfaces as options, so a gateway on a
		// disabled interface reads back without one; the search rows keep it.
		search, err := c.Routing().GatewaysSearch(ctx)
		if err != nil {
			return nil, err
		}
		for _, row := range search.Rows {
			if row.Uuid == id {
				g.Interface = api.SelectedMap(row.Interface)
			}
		}
		return g, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, g *routing.Gateway) error {
		return c.Routing().UpdateGateway(ctx, id, g)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Routing().DeleteGateway(ctx, id)
	},
}
