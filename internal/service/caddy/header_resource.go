package caddy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/caddy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// headerDefinition is opnsense_caddy_header.
var headerDefinition = generic.Definition[caddy.Header, headerResourceModel]{
	ServiceName: "caddy",
	TypeName:    "header",

	ResourceSchema:   headerResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(headerResourceSchema(), "id"),

	FromModel: convertHeaderSchemaToStruct,
	ToModel:   convertHeaderStructToSchema,

	GetID: func(m *headerResourceModel) types.String { return m.Id },
	SetID: func(m *headerResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *caddy.Header) (string, error) {
		return c.Caddy().AddHeader(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*caddy.Header, error) {
		return c.Caddy().GetHeader(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *caddy.Header) error {
		return c.Caddy().UpdateHeader(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Caddy().DeleteHeader(ctx, id)
	},
}
