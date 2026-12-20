package caddy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/caddy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// handlerDefinition is opnsense_caddy_handler.
var handlerDefinition = generic.Definition[caddy.Handle, handlerResourceModel]{
	ServiceName: "caddy",
	TypeName:    "handler",

	ResourceSchema:   handlerResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(handlerResourceSchema(), "id"),

	FromModel: convertHandlerSchemaToStruct,
	ToModel:   convertHandlerStructToSchema,

	GetID: func(m *handlerResourceModel) types.String { return m.Id },
	SetID: func(m *handlerResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *caddy.Handle) (string, error) {
		return c.Caddy().AddHandle(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*caddy.Handle, error) {
		return c.Caddy().GetHandle(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *caddy.Handle) error {
		return c.Caddy().UpdateHandle(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Caddy().DeleteHandle(ctx, id)
	},
}
