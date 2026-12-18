package ipsec

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/ipsec"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// pskDefinition is opnsense_ipsec_psk.
var pskDefinition = generic.Definition[ipsec.IPsecPSK, pskResourceModel]{
	ServiceName: "ipsec",
	TypeName:    "psk",

	ResourceSchema:   pskResourceSchema(),
	DataSourceSchema: pskDataSourceSchema(),

	FromModel: convertPskSchemaToStruct,
	ToModel:   convertPskStructToSchema,

	GetID: func(m *pskResourceModel) types.String { return m.Id },
	SetID: func(m *pskResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *ipsec.IPsecPSK) (string, error) {
		return c.Ipsec().AddIPsecPSK(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*ipsec.IPsecPSK, error) {
		return c.Ipsec().GetIPsecPSK(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *ipsec.IPsecPSK) error {
		return c.Ipsec().UpdateIPsecPSK(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Ipsec().DeleteIPsecPSK(ctx, id)
	},
}
