package kea

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/kea"
)

func TestConvertReservationOptions(t *testing.T) {
	v4, err := convertDhcpv4ReservationStructToSchema(&kea.ReservationV4{Subnet: "s", IpAddress: "192.0.2.10", Option: api.SelectedMapList{"opt-uuid"}})
	if err != nil || len(v4.Options.Elements()) != 1 {
		t.Fatalf("unexpected v4 model: %+v (%v)", v4, err)
	}
	if out, _ := convertDhcpv4ReservationSchemaToStruct(v4); len(out.Option) != 1 || out.Option[0] != "opt-uuid" {
		t.Fatalf("unexpected v4 struct: %+v", out)
	}

	v6, err := convertDhcpv6ReservationStructToSchema(&kea.ReservationV6{Subnet: "s", IpAddress: "2001:db8::10", Option: api.SelectedMapList{""}})
	if err != nil || v6.Options.IsNull() || len(v6.Options.Elements()) != 0 {
		t.Fatalf("expected an empty v6 options set: %+v (%v)", v6, err)
	}
	if out, _ := convertDhcpv6ReservationSchemaToStruct(v6); len(out.Option) != 0 {
		t.Fatalf("unexpected v6 struct: %+v", out)
	}
}
