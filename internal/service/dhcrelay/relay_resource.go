package dhcrelay

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/dhcrelay"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// relayDefinition is opnsense_dhcp_relay (empty TypeName).
var relayDefinition = generic.Definition[dhcrelay.Relay, relayResourceModel]{
	ServiceName: "dhcp_relay",

	ResourceSchema:   relayResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(relayResourceSchema(), "id"),

	FromModel: convertRelaySchemaToStruct,
	ToModel:   convertRelayStructToSchema,

	GetID: func(m *relayResourceModel) types.String { return m.Id },
	SetID: func(m *relayResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, r *dhcrelay.Relay) (string, error) {
		return c.Dhcrelay().AddRelay(ctx, r)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*dhcrelay.Relay, error) {
		return c.Dhcrelay().GetRelay(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, r *dhcrelay.Relay) error {
		return c.Dhcrelay().UpdateRelay(ctx, id, r)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Dhcrelay().DeleteRelay(ctx, id)
	},
}
