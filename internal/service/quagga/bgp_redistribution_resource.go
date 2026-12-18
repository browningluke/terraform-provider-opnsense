package quagga

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// bgpRedistributionDefinition is opnsense_quagga_bgp_redistribution.
var bgpRedistributionDefinition = generic.Definition[quagga.BGPRedistribution, bgpRedistributionResourceModel]{
	ServiceName: "quagga",
	TypeName:    "bgp_redistribution",

	ResourceSchema:   bgpRedistributionResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(bgpRedistributionResourceSchema(), "id"),

	FromModel: convertBGPRedistributionSchemaToStruct,
	ToModel:   convertBGPRedistributionStructToSchema,

	GetID: func(m *bgpRedistributionResourceModel) types.String { return m.Id },
	SetID: func(m *bgpRedistributionResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *quagga.BGPRedistribution) (string, error) {
		return c.Quagga().AddBGPRedistribution(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*quagga.BGPRedistribution, error) {
		return c.Quagga().GetBGPRedistribution(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *quagga.BGPRedistribution) error {
		return c.Quagga().UpdateBGPRedistribution(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Quagga().DeleteBGPRedistribution(ctx, id)
	},
}
