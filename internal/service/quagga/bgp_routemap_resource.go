package quagga

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// bgpRouteMapDefinition is opnsense_quagga_bgp_routemap.
var bgpRouteMapDefinition = generic.Definition[quagga.BGPRouteMap, bgpRouteMapResourceModel]{
	ServiceName: "quagga",
	TypeName:    "bgp_routemap",

	ResourceSchema:   bgpRouteMapResourceSchema(),
	DataSourceSchema: bgpRouteMapDataSourceSchema(),

	FromModel: convertBGPRouteMapSchemaToStruct,
	ToModel:   convertBGPRouteMapStructToSchema,

	GetID: func(m *bgpRouteMapResourceModel) types.String { return m.Id },
	SetID: func(m *bgpRouteMapResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *quagga.BGPRouteMap) (string, error) {
		return c.Quagga().AddBGPRouteMap(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*quagga.BGPRouteMap, error) {
		return c.Quagga().GetBGPRouteMap(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *quagga.BGPRouteMap) error {
		return c.Quagga().UpdateBGPRouteMap(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Quagga().DeleteBGPRouteMap(ctx, id)
	},
}
