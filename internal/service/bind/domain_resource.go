package bind

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/bind"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// domainDefinition is opnsense_bind_domain, a primary zone.
var domainDefinition = generic.Definition[bind.PrimaryDomain, domainResourceModel]{
	ServiceName: "bind",
	TypeName:    "domain",

	ResourceSchema:   domainResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(domainResourceSchema(), "id"),

	FromModel: convertDomainSchemaToStruct,
	ToModel:   convertDomainStructToSchema,

	GetID: func(m *domainResourceModel) types.String { return m.Id },
	SetID: func(m *domainResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *bind.PrimaryDomain) (string, error) {
		return c.Bind().AddPrimaryDomain(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*bind.PrimaryDomain, error) {
		d, err := c.Bind().GetPrimaryDomain(ctx, id)
		if err != nil {
			return nil, err
		}
		return d, requirePrimary(d)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *bind.PrimaryDomain) error {
		return c.Bind().UpdatePrimaryDomain(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Bind().DeletePrimaryDomain(ctx, id)
	},
}
