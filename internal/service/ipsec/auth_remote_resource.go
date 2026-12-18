package ipsec

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/ipsec"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// authRemoteDefinition is opnsense_ipsec_auth_remote.
var authRemoteDefinition = generic.Definition[ipsec.IPsecAuthRemote, authRemoteResourceModel]{
	ServiceName: "ipsec",
	TypeName:    "auth_remote",

	ResourceSchema:   authRemoteResourceSchema(),
	DataSourceSchema: authRemoteDataSourceSchema(),

	FromModel: convertAuthRemoteSchemaToStruct,
	ToModel:   convertAuthRemoteStructToSchema,

	GetID: func(m *authRemoteResourceModel) types.String { return m.Id },
	SetID: func(m *authRemoteResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *ipsec.IPsecAuthRemote) (string, error) {
		return c.Ipsec().AddIPsecAuthRemote(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*ipsec.IPsecAuthRemote, error) {
		return c.Ipsec().GetIPsecAuthRemote(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *ipsec.IPsecAuthRemote) error {
		return c.Ipsec().UpdateIPsecAuthRemote(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Ipsec().DeleteIPsecAuthRemote(ctx, id)
	},
}
