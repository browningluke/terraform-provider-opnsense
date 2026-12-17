package openvpn

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/openvpn"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// instanceDefinition is opnsense_openvpn_instance. The generic layer reads
// it back after Create, so state gets the vpn_id OPNsense assigns.
var instanceDefinition = generic.Definition[openvpn.Instance, instanceResourceModel]{
	ServiceName: "openvpn",
	TypeName:    "instance",

	ResourceSchema:   instanceResourceSchema(),
	DataSourceSchema: instanceDataSourceSchema(),

	FromModel: convertInstanceSchemaToStruct,
	ToModel:   convertInstanceStructToSchema,

	GetID: func(m *instanceResourceModel) types.String { return m.Id },
	SetID: func(m *instanceResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, inst *openvpn.Instance) (string, error) {
		return c.Openvpn().AddInstance(ctx, inst)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*openvpn.Instance, error) {
		return c.Openvpn().GetInstance(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, inst *openvpn.Instance) error {
		return c.Openvpn().UpdateInstance(ctx, id, inst)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Openvpn().DeleteInstance(ctx, id)
	},
}
