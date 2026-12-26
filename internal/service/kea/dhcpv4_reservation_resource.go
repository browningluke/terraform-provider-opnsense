package kea

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// dhcpv4ReservationDefinition is opnsense_kea_dhcpv4_reservation; the generic package supplies the
// Terraform lifecycle for both the resource and the data source.
var dhcpv4ReservationDefinition = generic.Definition[kea.ReservationV4, dhcpv4ReservationResourceModel]{
	ServiceName: "kea",
	TypeName:    "dhcpv4_reservation",

	ResourceSchema:   dhcpv4ReservationResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(dhcpv4ReservationResourceSchema(), "id"),

	FromModel: convertDhcpv4ReservationSchemaToStruct,
	ToModel:   convertDhcpv4ReservationStructToSchema,

	GetID: func(m *dhcpv4ReservationResourceModel) types.String { return m.Id },
	SetID: func(m *dhcpv4ReservationResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, r *kea.ReservationV4) (string, error) {
		return c.Kea().AddReservationV4(ctx, r)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*kea.ReservationV4, error) {
		return c.Kea().GetReservationV4(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, r *kea.ReservationV4) error {
		return c.Kea().UpdateReservationV4(ctx, id, r)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Kea().DeleteReservationV4(ctx, id)
	},
}
