package dnsmasq

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/dnsmasq"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// tagDefinition is opnsense_dnsmasq_tag.
var tagDefinition = generic.Definition[dnsmasq.Tag, tagResourceModel]{
	ServiceName: "dnsmasq",
	TypeName:    "tag",

	ResourceSchema:   tagResourceSchema(),
	DataSourceSchema: tagDataSourceSchema(),

	FromModel: convertTagSchemaToStruct,
	ToModel:   convertTagStructToSchema,

	GetID: func(m *tagResourceModel) types.String { return m.Id },
	SetID: func(m *tagResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *dnsmasq.Tag) (string, error) {
		return c.Dnsmasq().AddTag(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*dnsmasq.Tag, error) {
		return c.Dnsmasq().GetTag(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *dnsmasq.Tag) error {
		return c.Dnsmasq().UpdateTag(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Dnsmasq().DeleteTag(ctx, id)
	},
}
