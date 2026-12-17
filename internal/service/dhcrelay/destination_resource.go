package dhcrelay

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/dhcrelay"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// destinationDefinition is opnsense_dhcp_relay_destination.
var destinationDefinition = generic.Definition[dhcrelay.Destination, destinationResourceModel]{
	ServiceName: "dhcp_relay",
	TypeName:    "destination",

	ResourceSchema:   destinationResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(destinationResourceSchema(), "id"),

	FromModel: convertDestinationSchemaToStruct,
	ToModel:   convertDestinationStructToSchema,

	GetID: func(m *destinationResourceModel) types.String { return m.Id },
	SetID: func(m *destinationResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, d *dhcrelay.Destination) (string, error) {
		return c.Dhcrelay().AddDestination(ctx, d)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*dhcrelay.Destination, error) {
		return c.Dhcrelay().GetDestination(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, d *dhcrelay.Destination) error {
		return c.Dhcrelay().UpdateDestination(ctx, id, d)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Dhcrelay().DeleteDestination(ctx, id)
	},
}
