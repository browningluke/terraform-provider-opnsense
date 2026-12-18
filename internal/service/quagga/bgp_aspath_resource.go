package quagga

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// bgpASPathDefinition is opnsense_quagga_bgp_aspath.
var bgpASPathDefinition = generic.Definition[quagga.BGPASPath, bgpASPathResourceModel]{
	ServiceName: "quagga",
	TypeName:    "bgp_aspath",

	ResourceSchema:   bgpASPathResourceSchema(),
	DataSourceSchema: bgpASPathDataSourceSchema(),

	FromModel: convertBGPASPathSchemaToStruct,
	ToModel:   convertBGPASPathStructToSchema,

	GetID: func(m *bgpASPathResourceModel) types.String { return m.Id },
	SetID: func(m *bgpASPathResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *quagga.BGPASPath) (string, error) {
		return c.Quagga().AddBGPASPath(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*quagga.BGPASPath, error) {
		return c.Quagga().GetBGPASPath(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *quagga.BGPASPath) error {
		return c.Quagga().UpdateBGPASPath(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Quagga().DeleteBGPASPath(ctx, id)
	},
}
