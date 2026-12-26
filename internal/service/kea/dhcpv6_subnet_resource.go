package kea

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// dhcpv6SubnetDefinition is opnsense_kea_dhcpv6_subnet; the generic package supplies the
// Terraform lifecycle for both the resource and the data source.
var dhcpv6SubnetDefinition = generic.Definition[kea.SubnetV6, dhcpv6SubnetResourceModel]{
	ServiceName: "kea",
	TypeName:    "dhcpv6_subnet",

	ResourceSchema:   dhcpv6SubnetResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(dhcpv6SubnetResourceSchema(), "id"),

	FromModel: convertDhcpv6SubnetSchemaToStruct,
	ToModel:   convertDhcpv6SubnetStructToSchema,

	GetID: func(m *dhcpv6SubnetResourceModel) types.String { return m.Id },
	SetID: func(m *dhcpv6SubnetResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, r *kea.SubnetV6) (string, error) {
		return c.Kea().AddSubnetV6(ctx, r)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*kea.SubnetV6, error) {
		return c.Kea().GetSubnetV6(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, r *kea.SubnetV6) error {
		return c.Kea().UpdateSubnetV6(ctx, id, r)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Kea().DeleteSubnetV6(ctx, id)
	},
}
