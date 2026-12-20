package openvpn

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/openvpn"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// staticKeyDefinition is opnsense_openvpn_static_key.
var staticKeyDefinition = generic.Definition[openvpn.StaticKey, staticKeyResourceModel]{
	ServiceName: "openvpn",
	TypeName:    "static_key",

	ResourceSchema:   staticKeyResourceSchema(),
	DataSourceSchema: staticKeyDataSourceSchema(),

	FromModel: convertStaticKeySchemaToStruct,
	ToModel:   convertStaticKeyStructToSchema,

	MergeWriteOnly: mergeStaticKeyWriteOnly,

	GetID: func(m *staticKeyResourceModel) types.String { return m.Id },
	SetID: func(m *staticKeyResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, key *openvpn.StaticKey) (string, error) {
		return c.Openvpn().AddStaticKey(ctx, key)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*openvpn.StaticKey, error) {
		return c.Openvpn().GetStaticKey(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, key *openvpn.StaticKey) error {
		return c.Openvpn().UpdateStaticKey(ctx, id, key)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Openvpn().DeleteStaticKey(ctx, id)
	},
}
