package dnsmasq

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/dnsmasq"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// bootDefinition is opnsense_dnsmasq_boot.
var bootDefinition = generic.Definition[dnsmasq.Boot, bootResourceModel]{
	ServiceName: "dnsmasq",
	TypeName:    "boot",

	ResourceSchema:   bootResourceSchema(),
	DataSourceSchema: bootDataSourceSchema(),

	FromModel: convertBootSchemaToStruct,
	ToModel:   convertBootStructToSchema,

	GetID: func(m *bootResourceModel) types.String { return m.Id },
	SetID: func(m *bootResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *dnsmasq.Boot) (string, error) {
		return c.Dnsmasq().AddBoot(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*dnsmasq.Boot, error) {
		return c.Dnsmasq().GetBoot(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *dnsmasq.Boot) error {
		return c.Dnsmasq().UpdateBoot(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Dnsmasq().DeleteBoot(ctx, id)
	},
}
