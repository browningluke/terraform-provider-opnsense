package caddy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/caddy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// basicAuthDefinition is opnsense_caddy_basic_auth.
var basicAuthDefinition = generic.Definition[caddy.BasicAuth, basicAuthResourceModel]{
	ServiceName: "caddy",
	TypeName:    "basic_auth",

	ResourceSchema:   basicAuthResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(basicAuthResourceSchema(), "id"),

	FromModel: convertBasicAuthSchemaToStruct,
	ToModel:   convertBasicAuthStructToSchema,

	GetID: func(m *basicAuthResourceModel) types.String { return m.Id },
	SetID: func(m *basicAuthResourceModel, id types.String) { m.Id = id },

	// OPNsense stores only a hash and returns the password empty.
	MergeWriteOnly: func(prior, read *basicAuthResourceModel) {
		if prior != nil {
			read.Password = prior.Password
		}
	},

	Create: func(ctx context.Context, c opnsense.Client, v *caddy.BasicAuth) (string, error) {
		return c.Caddy().AddBasicAuth(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*caddy.BasicAuth, error) {
		return c.Caddy().GetBasicAuth(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *caddy.BasicAuth) error {
		return c.Caddy().UpdateBasicAuth(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Caddy().DeleteBasicAuth(ctx, id)
	},
}
