package ipsec

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/ipsec"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// connectionDefinition is opnsense_ipsec_connection.
var connectionDefinition = generic.Definition[ipsec.IPsecConnection, connectionResourceModel]{
	ServiceName: "ipsec",
	TypeName:    "connection",

	ResourceSchema:   connectionResourceSchema(),
	DataSourceSchema: connectionDataSourceSchema(),

	FromModel: convertConnectionSchemaToStruct,
	ToModel:   convertConnectionStructToSchema,

	GetID: func(m *connectionResourceModel) types.String { return m.Id },
	SetID: func(m *connectionResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *ipsec.IPsecConnection) (string, error) {
		return c.Ipsec().AddIPsecConnection(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*ipsec.IPsecConnection, error) {
		return c.Ipsec().GetIPsecConnection(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *ipsec.IPsecConnection) error {
		return c.Ipsec().UpdateIPsecConnection(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Ipsec().DeleteIPsecConnection(ctx, id)
	},
}
