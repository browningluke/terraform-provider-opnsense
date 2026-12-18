package wireguard

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/wireguard"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// clientDefinition is opnsense_wireguard_client.
var clientDefinition = generic.Definition[wireguard.Client, clientResourceModel]{
	ServiceName: "wireguard",
	TypeName:    "client",

	ResourceSchema:   clientResourceSchema(),
	DataSourceSchema: clientDataSourceSchema(),

	FromModel: convertClientSchemaToStruct,
	ToModel:   convertClientStructToSchema,

	GetID: func(m *clientResourceModel) types.String { return m.Id },
	SetID: func(m *clientResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *wireguard.Client) (string, error) {
		return c.Wireguard().AddClient(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*wireguard.Client, error) {
		return c.Wireguard().GetClient(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *wireguard.Client) error {
		// OPNsense keeps the peer-to-instance association on the client, in a
		// field this schema does not model, and clears it when setClient omits
		// it. Carry the current value through so an update does not detach the peer.
		current, err := c.Wireguard().GetClient(ctx, id)
		if err != nil {
			return fmt.Errorf("unable to read wg client before update: %w", err)
		}
		v.Servers = current.Servers
		return c.Wireguard().UpdateClient(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Wireguard().DeleteClient(ctx, id)
	},
}
