package caddy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/caddy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// layer4RouteDefinition is opnsense_caddy_layer4_route.
var layer4RouteDefinition = generic.Definition[caddy.Layer4, layer4RouteResourceModel]{
	ServiceName: "caddy",
	TypeName:    "layer4_route",

	ResourceSchema:   layer4RouteResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(layer4RouteResourceSchema(), "id"),

	FromModel: convertLayer4RouteSchemaToStruct,
	ToModel:   convertLayer4RouteStructToSchema,

	GetID: func(m *layer4RouteResourceModel) types.String { return m.Id },
	SetID: func(m *layer4RouteResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *caddy.Layer4) (string, error) {
		return c.Caddy().AddLayer4(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*caddy.Layer4, error) {
		return c.Caddy().GetLayer4(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *caddy.Layer4) error {
		return c.Caddy().UpdateLayer4(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Caddy().DeleteLayer4(ctx, id)
	},
}
