package firewall

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/firewall"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// natDefinition is opnsense_firewall_nat (Firewall > NAT > Source NAT rules).
var natDefinition = generic.Definition[firewall.NAT, natResourceModel]{
	ServiceName: "firewall",
	TypeName:    "nat",

	ResourceSchema:   natResourceSchema(),
	DataSourceSchema: natDataSourceSchema(),

	FromModel: convertNATSchemaToStruct,
	ToModel:   convertNATStructToSchema,

	GetID: func(m *natResourceModel) types.String { return m.Id },
	SetID: func(m *natResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, d *firewall.NAT) (string, error) {
		return c.Firewall().AddNAT(ctx, d)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*firewall.NAT, error) {
		return c.Firewall().GetNAT(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, d *firewall.NAT) error {
		return c.Firewall().UpdateNAT(ctx, id, d)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Firewall().DeleteNAT(ctx, id)
	},
}
