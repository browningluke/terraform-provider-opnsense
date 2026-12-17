package openvpn

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/openvpn"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// clientOverwriteDefinition is opnsense_openvpn_client_overwrite.
var clientOverwriteDefinition = generic.Definition[openvpn.ClientOverwrite, clientOverwriteResourceModel]{
	ServiceName: "openvpn",
	TypeName:    "client_overwrite",

	ResourceSchema:   clientOverwriteResourceSchema(),
	DataSourceSchema: clientOverwriteDataSourceSchema(),

	FromModel: convertClientOverwriteSchemaToStruct,
	ToModel:   convertClientOverwriteStructToSchema,

	GetID: func(m *clientOverwriteResourceModel) types.String { return m.Id },
	SetID: func(m *clientOverwriteResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, cso *openvpn.ClientOverwrite) (string, error) {
		return c.Openvpn().AddClientOverwrite(ctx, cso)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*openvpn.ClientOverwrite, error) {
		return c.Openvpn().GetClientOverwrite(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, cso *openvpn.ClientOverwrite) error {
		return c.Openvpn().UpdateClientOverwrite(ctx, id, cso)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Openvpn().DeleteClientOverwrite(ctx, id)
	},
}
