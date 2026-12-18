package ipsec

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/ipsec"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// vtiDefinition is opnsense_ipsec_vti.
var vtiDefinition = generic.Definition[ipsec.IPsecVTI, vtiResourceModel]{
	ServiceName: "ipsec",
	TypeName:    "vti",

	ResourceSchema:   vtiResourceSchema(),
	DataSourceSchema: vtiDataSourceSchema(),

	FromModel: convertVtiSchemaToStruct,
	ToModel:   convertVtiStructToSchema,

	GetID: func(m *vtiResourceModel) types.String { return m.Id },
	SetID: func(m *vtiResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *ipsec.IPsecVTI) (string, error) {
		return c.Ipsec().AddIPsecVTI(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*ipsec.IPsecVTI, error) {
		return c.Ipsec().GetIPsecVTI(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *ipsec.IPsecVTI) error {
		return c.Ipsec().UpdateIPsecVTI(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Ipsec().DeleteIPsecVTI(ctx, id)
	},
}
