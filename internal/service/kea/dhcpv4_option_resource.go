package kea

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// dhcpv4OptionDefinition is opnsense_kea_dhcpv4_option.
var dhcpv4OptionDefinition = generic.Definition[kea.OptionV4, keaOptionResourceModel]{
	ServiceName: "kea",
	TypeName:    "dhcpv4_option",

	ResourceSchema:   dhcpv4OptionResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(dhcpv4OptionResourceSchema(), "id"),

	FromModel: convertDhcpv4OptionSchemaToStruct,
	ToModel:   convertDhcpv4OptionStructToSchema,

	GetID: func(m *keaOptionResourceModel) types.String { return m.Id },
	SetID: func(m *keaOptionResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, o *kea.OptionV4) (string, error) {
		return c.Kea().AddOptionV4(ctx, o)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*kea.OptionV4, error) {
		return c.Kea().GetOptionV4(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, o *kea.OptionV4) error {
		return c.Kea().UpdateOptionV4(ctx, id, o)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Kea().DeleteOptionV4(ctx, id)
	},
}
