package dnsmasq

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/dnsmasq"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// rangeDefinition is opnsense_dnsmasq_range.
var rangeDefinition = generic.Definition[dnsmasq.Range, rangeResourceModel]{
	ServiceName: "dnsmasq",
	TypeName:    "range",

	ResourceSchema:   rangeResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(rangeResourceSchema(), "id"),

	FromModel: convertRangeSchemaToStruct,
	ToModel:   convertRangeStructToSchema,

	GetID: func(m *rangeResourceModel) types.String { return m.Id },
	SetID: func(m *rangeResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *dnsmasq.Range) (string, error) {
		return c.Dnsmasq().AddRange(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*dnsmasq.Range, error) {
		return c.Dnsmasq().GetRange(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *dnsmasq.Range) error {
		return c.Dnsmasq().UpdateRange(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Dnsmasq().DeleteRange(ctx, id)
	},
}
