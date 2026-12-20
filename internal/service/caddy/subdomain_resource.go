package caddy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/caddy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// subdomainDefinition is opnsense_caddy_subdomain.
var subdomainDefinition = generic.Definition[caddy.Subdomain, subdomainResourceModel]{
	ServiceName: "caddy",
	TypeName:    "subdomain",

	ResourceSchema:   subdomainResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(subdomainResourceSchema(), "id"),

	FromModel: convertSubdomainSchemaToStruct,
	ToModel:   convertSubdomainStructToSchema,

	GetID: func(m *subdomainResourceModel) types.String { return m.Id },
	SetID: func(m *subdomainResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *caddy.Subdomain) (string, error) {
		return c.Caddy().AddSubdomain(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*caddy.Subdomain, error) {
		return c.Caddy().GetSubdomain(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *caddy.Subdomain) error {
		return c.Caddy().UpdateSubdomain(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Caddy().DeleteSubdomain(ctx, id)
	},
}
