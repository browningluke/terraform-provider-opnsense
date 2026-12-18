package quagga

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// bgpCommunityListDefinition is opnsense_quagga_bgp_communitylist.
var bgpCommunityListDefinition = generic.Definition[quagga.BGPCommunityList, bgpCommunityListResourceModel]{
	ServiceName: "quagga",
	TypeName:    "bgp_communitylist",

	ResourceSchema:   bgpCommunityListResourceSchema(),
	DataSourceSchema: bgpCommunityListDataSourceSchema(),

	FromModel: convertBGPCommunityListSchemaToStruct,
	ToModel:   convertBGPCommunityListStructToSchema,

	GetID: func(m *bgpCommunityListResourceModel) types.String { return m.Id },
	SetID: func(m *bgpCommunityListResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *quagga.BGPCommunityList) (string, error) {
		return c.Quagga().AddBGPCommunityList(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*quagga.BGPCommunityList, error) {
		return c.Quagga().GetBGPCommunityList(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *quagga.BGPCommunityList) error {
		return c.Quagga().UpdateBGPCommunityList(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Quagga().DeleteBGPCommunityList(ctx, id)
	},
}
