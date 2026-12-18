package dnsmasq

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/dnsmasq"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// domainDefinition is opnsense_dnsmasq_domain.
var domainDefinition = generic.Definition[dnsmasq.Domain, domainResourceModel]{
	ServiceName: "dnsmasq",
	TypeName:    "domain",

	ResourceSchema:   domainResourceSchema(),
	DataSourceSchema: domainDataSourceSchema(),

	FromModel: convertDomainSchemaToStruct,
	ToModel:   convertDomainStructToSchema,

	GetID: func(m *domainResourceModel) types.String { return m.Id },
	SetID: func(m *domainResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *dnsmasq.Domain) (string, error) {
		return c.Dnsmasq().AddDomain(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*dnsmasq.Domain, error) {
		return c.Dnsmasq().GetDomain(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *dnsmasq.Domain) error {
		return c.Dnsmasq().UpdateDomain(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Dnsmasq().DeleteDomain(ctx, id)
	},
}
