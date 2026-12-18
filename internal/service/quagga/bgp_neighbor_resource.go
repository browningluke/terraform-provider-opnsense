package quagga

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// bgpNeighborDefinition is opnsense_quagga_bgp_neighbor.
var bgpNeighborDefinition = generic.Definition[quagga.BGPNeighbor, bgpNeighborResourceModel]{
	ServiceName: "quagga",
	TypeName:    "bgp_neighbor",

	ResourceSchema:   quaggaBGPNeighborResourceSchema(),
	DataSourceSchema: bgpNeighborDataSourceSchema(),

	FromModel: convertBGPNeighborSchemaToStruct,
	ToModel:   convertBGPNeighborStructToSchema,

	GetID: func(m *bgpNeighborResourceModel) types.String { return m.Id },
	SetID: func(m *bgpNeighborResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *quagga.BGPNeighbor) (string, error) {
		return c.Quagga().AddBGPNeighbor(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*quagga.BGPNeighbor, error) {
		return c.Quagga().GetBGPNeighbor(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *quagga.BGPNeighbor) error {
		return c.Quagga().UpdateBGPNeighbor(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Quagga().DeleteBGPNeighbor(ctx, id)
	},
}
