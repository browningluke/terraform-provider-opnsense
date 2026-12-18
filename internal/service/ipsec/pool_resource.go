package ipsec

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/ipsec"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// poolDefinition is opnsense_ipsec_pool.
var poolDefinition = generic.Definition[ipsec.IPsecPool, poolResourceModel]{
	ServiceName: "ipsec",
	TypeName:    "pool",

	ResourceSchema:   poolResourceSchema(),
	DataSourceSchema: poolDataSourceSchema(),

	FromModel: convertPoolSchemaToStruct,
	ToModel:   convertPoolStructToSchema,

	GetID: func(m *poolResourceModel) types.String { return m.Id },
	SetID: func(m *poolResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *ipsec.IPsecPool) (string, error) {
		return c.Ipsec().AddIPsecPool(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*ipsec.IPsecPool, error) {
		return c.Ipsec().GetIPsecPool(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *ipsec.IPsecPool) error {
		return c.Ipsec().UpdateIPsecPool(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Ipsec().DeleteIPsecPool(ctx, id)
	},
}
