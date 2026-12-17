package routes

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/routes"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// routeDefinition is opnsense_route. TypeName is empty because the type
// name is opnsense_route, not opnsense_routes_route.
var routeDefinition = generic.Definition[routes.Route, routeResourceModel]{
	ServiceName: "route",

	ResourceSchema:   routeResourceSchema(),
	DataSourceSchema: routeDataSourceSchema(),

	FromModel: convertRouteSchemaToStruct,
	ToModel:   convertRouteStructToSchema,

	GetID: func(m *routeResourceModel) types.String { return m.Id },
	SetID: func(m *routeResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, r *routes.Route) (string, error) {
		return c.Routes().AddRoute(ctx, r)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*routes.Route, error) {
		return c.Routes().GetRoute(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, r *routes.Route) error {
		return c.Routes().UpdateRoute(ctx, id, r)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Routes().DeleteRoute(ctx, id)
	},
}
