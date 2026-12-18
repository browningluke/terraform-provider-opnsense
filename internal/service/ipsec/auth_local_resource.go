package ipsec

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/ipsec"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// authLocalDefinition is opnsense_ipsec_auth_local.
var authLocalDefinition = generic.Definition[ipsec.IPsecAuthLocal, authLocalResourceModel]{
	ServiceName: "ipsec",
	TypeName:    "auth_local",

	ResourceSchema:   authLocalResourceSchema(),
	DataSourceSchema: authLocalDataSourceSchema(),

	FromModel: convertAuthLocalSchemaToStruct,
	ToModel:   convertAuthLocalStructToSchema,

	GetID: func(m *authLocalResourceModel) types.String { return m.Id },
	SetID: func(m *authLocalResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *ipsec.IPsecAuthLocal) (string, error) {
		return c.Ipsec().AddIPsecAuthLocal(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*ipsec.IPsecAuthLocal, error) {
		return c.Ipsec().GetIPsecAuthLocal(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *ipsec.IPsecAuthLocal) error {
		return c.Ipsec().UpdateIPsecAuthLocal(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Ipsec().DeleteIPsecAuthLocal(ctx, id)
	},
}
