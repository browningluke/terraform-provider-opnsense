package kea

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// dhcpv6ReservationDefinition is opnsense_kea_dhcpv6_reservation; the generic package supplies the
// Terraform lifecycle for both the resource and the data source.
var dhcpv6ReservationDefinition = generic.Definition[kea.ReservationV6, dhcpv6ReservationResourceModel]{
	ServiceName: "kea",
	TypeName:    "dhcpv6_reservation",

	ResourceSchema:   dhcpv6ReservationResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(dhcpv6ReservationResourceSchema(), "id"),

	FromModel: convertDhcpv6ReservationSchemaToStruct,
	ToModel:   convertDhcpv6ReservationStructToSchema,

	GetID: func(m *dhcpv6ReservationResourceModel) types.String { return m.Id },
	SetID: func(m *dhcpv6ReservationResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, r *kea.ReservationV6) (string, error) {
		return c.Kea().AddReservationV6(ctx, r)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*kea.ReservationV6, error) {
		return c.Kea().GetReservationV6(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, r *kea.ReservationV6) error {
		return c.Kea().UpdateReservationV6(ctx, id, r)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Kea().DeleteReservationV6(ctx, id)
	},
}
