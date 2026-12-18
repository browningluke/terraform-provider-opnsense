package wireguard

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/wireguard"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// serverDefinition is opnsense_wireguard_server.
var serverDefinition = generic.Definition[wireguard.Server, serverResourceModel]{
	ServiceName: "wireguard",
	TypeName:    "server",

	ResourceSchema:   serverResourceSchema(),
	DataSourceSchema: serverDataSourceSchema(),

	FromModel: convertServerSchemaToStruct,
	ToModel:   convertServerStructToSchema,

	GetID: func(m *serverResourceModel) types.String { return m.Id },
	SetID: func(m *serverResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *wireguard.Server) (string, error) {
		return c.Wireguard().AddServer(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*wireguard.Server, error) {
		return c.Wireguard().GetServer(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *wireguard.Server) error {
		return c.Wireguard().UpdateServer(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Wireguard().DeleteServer(ctx, id)
	},
}
