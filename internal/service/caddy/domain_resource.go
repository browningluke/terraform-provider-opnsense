package caddy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/caddy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// domainDefinition is opnsense_caddy_domain.
var domainDefinition = generic.Definition[caddy.ReverseProxy, domainResourceModel]{
	ServiceName: "caddy",
	TypeName:    "domain",

	ResourceSchema:   domainResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(domainResourceSchema(), "id"),

	FromModel: convertDomainSchemaToStruct,
	ToModel:   convertDomainStructToSchema,

	GetID: func(m *domainResourceModel) types.String { return m.Id },
	SetID: func(m *domainResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *caddy.ReverseProxy) (string, error) {
		return c.Caddy().AddReverseProxy(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*caddy.ReverseProxy, error) {
		return c.Caddy().GetReverseProxy(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *caddy.ReverseProxy) error {
		return c.Caddy().UpdateReverseProxy(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Caddy().DeleteReverseProxy(ctx, id)
	},
}
