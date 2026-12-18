package quagga

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// bgpPrefixListDefinition is opnsense_quagga_bgp_prefixlist.
var bgpPrefixListDefinition = generic.Definition[quagga.BGPPrefixList, bgpPrefixListResourceModel]{
	ServiceName: "quagga",
	TypeName:    "bgp_prefixlist",

	ResourceSchema:   bgpPrefixListResourceSchema(),
	DataSourceSchema: bgpPrefixListDataSourceSchema(),

	FromModel: convertBGPPrefixListSchemaToStruct,
	ToModel:   convertBGPPrefixListStructToSchema,

	GetID: func(m *bgpPrefixListResourceModel) types.String { return m.Id },
	SetID: func(m *bgpPrefixListResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *quagga.BGPPrefixList) (string, error) {
		return c.Quagga().AddBGPPrefixList(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*quagga.BGPPrefixList, error) {
		return c.Quagga().GetBGPPrefixList(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *quagga.BGPPrefixList) error {
		return c.Quagga().UpdateBGPPrefixList(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Quagga().DeleteBGPPrefixList(ctx, id)
	},
}
