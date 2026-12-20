package caddy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/caddy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// openvpnStaticKeyDefinition is opnsense_caddy_openvpn_static_key.
var openvpnStaticKeyDefinition = generic.Definition[caddy.Layer4Openvpn, openvpnStaticKeyResourceModel]{
	ServiceName: "caddy",
	TypeName:    "openvpn_static_key",

	ResourceSchema:   openvpnStaticKeyResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(openvpnStaticKeyResourceSchema(), "id"),

	FromModel: convertOpenvpnStaticKeySchemaToStruct,
	ToModel:   convertOpenvpnStaticKeyStructToSchema,

	GetID: func(m *openvpnStaticKeyResourceModel) types.String { return m.Id },
	SetID: func(m *openvpnStaticKeyResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *caddy.Layer4Openvpn) (string, error) {
		return c.Caddy().AddLayer4Openvpn(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*caddy.Layer4Openvpn, error) {
		return c.Caddy().GetLayer4Openvpn(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *caddy.Layer4Openvpn) error {
		return c.Caddy().UpdateLayer4Openvpn(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Caddy().DeleteLayer4Openvpn(ctx, id)
	},
}
