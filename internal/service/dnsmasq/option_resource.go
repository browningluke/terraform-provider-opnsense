package dnsmasq

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/dnsmasq"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// optionDefinition is opnsense_dnsmasq_option.
var optionDefinition = generic.Definition[dnsmasq.Option, optionResourceModel]{
	ServiceName: "dnsmasq",
	TypeName:    "option",

	ResourceSchema:   optionResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(optionResourceSchema(), "id"),

	FromModel: convertOptionSchemaToStruct,
	ToModel:   convertOptionStructToSchema,

	GetID: func(m *optionResourceModel) types.String { return m.Id },
	SetID: func(m *optionResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *dnsmasq.Option) (string, error) {
		return c.Dnsmasq().AddOption(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*dnsmasq.Option, error) {
		return c.Dnsmasq().GetOption(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *dnsmasq.Option) error {
		return c.Dnsmasq().UpdateOption(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Dnsmasq().DeleteOption(ctx, id)
	},
}
