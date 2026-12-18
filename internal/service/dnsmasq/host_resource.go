package dnsmasq

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/dnsmasq"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// hostDefinition is opnsense_dnsmasq_host.
var hostDefinition = generic.Definition[dnsmasq.Host, hostResourceModel]{
	ServiceName: "dnsmasq",
	TypeName:    "host",

	ResourceSchema:   hostResourceSchema(),
	DataSourceSchema: hostDataSourceSchema(),

	FromModel: convertHostSchemaToStruct,
	ToModel:   convertHostStructToSchema,

	GetID: func(m *hostResourceModel) types.String { return m.Id },
	SetID: func(m *hostResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *dnsmasq.Host) (string, error) {
		return c.Dnsmasq().AddHost(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*dnsmasq.Host, error) {
		return c.Dnsmasq().GetHost(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *dnsmasq.Host) error {
		return c.Dnsmasq().UpdateHost(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Dnsmasq().DeleteHost(ctx, id)
	},
}
