package ipsec

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/ipsec"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// manualSpdDefinition is opnsense_ipsec_manual_spd.
var manualSpdDefinition = generic.Definition[ipsec.IPsecManualSPD, manualSpdResourceModel]{
	ServiceName: "ipsec",
	TypeName:    "manual_spd",

	ResourceSchema:   manualSpdResourceSchema(),
	DataSourceSchema: manualSpdDataSourceSchema(),

	FromModel: convertManualSpdSchemaToStruct,
	ToModel:   convertManualSpdStructToSchema,

	GetID: func(m *manualSpdResourceModel) types.String { return m.Id },
	SetID: func(m *manualSpdResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *ipsec.IPsecManualSPD) (string, error) {
		return c.Ipsec().AddIPsecManualSPD(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*ipsec.IPsecManualSPD, error) {
		return c.Ipsec().GetIPsecManualSPD(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *ipsec.IPsecManualSPD) error {
		return c.Ipsec().UpdateIPsecManualSPD(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Ipsec().DeleteIPsecManualSPD(ctx, id)
	},
}
