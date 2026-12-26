package kea

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// dhcpv6OptionDefinition is opnsense_kea_dhcpv6_option.
var dhcpv6OptionDefinition = generic.Definition[kea.OptionV6, keaOptionResourceModel]{
	ServiceName: "kea",
	TypeName:    "dhcpv6_option",

	ResourceSchema:   dhcpv6OptionResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(dhcpv6OptionResourceSchema(), "id"),

	FromModel: convertDhcpv6OptionSchemaToStruct,
	ToModel:   convertDhcpv6OptionStructToSchema,

	GetID: func(m *keaOptionResourceModel) types.String { return m.Id },
	SetID: func(m *keaOptionResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, o *kea.OptionV6) (string, error) {
		return c.Kea().AddOptionV6(ctx, o)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*kea.OptionV6, error) {
		return c.Kea().GetOptionV6(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, o *kea.OptionV6) error {
		return c.Kea().UpdateOptionV6(ctx, id, o)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Kea().DeleteOptionV6(ctx, id)
	},
}
