package haproxy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/haproxy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// serverDefinition is opnsense_haproxy_server. There is no data source.
var serverDefinition = generic.Definition[haproxy.Server, serverResourceModel]{
	ServiceName: "haproxy",
	TypeName:    "server",

	ResourceSchema: serverResourceSchema(),

	FromModel: convertServerSchemaToStruct,
	ToModel:   convertServerStructToSchema,

	GetID: func(m *serverResourceModel) types.String { return m.Id },
	SetID: func(m *serverResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *haproxy.Server) (string, error) {
		return c.Haproxy().AddServer(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*haproxy.Server, error) {
		return c.Haproxy().GetServer(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *haproxy.Server) error {
		return c.Haproxy().UpdateServer(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Haproxy().DeleteServer(ctx, id)
	},
}
