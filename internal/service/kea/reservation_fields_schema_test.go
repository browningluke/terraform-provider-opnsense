package kea

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/kea"
)

func TestConvertDhcpv4ReservationOptionData(t *testing.T) {
	in := &kea.ReservationV4{
		Subnet: "s", IpAddress: "192.0.2.10", HwAddress: "aa:bb:cc:dd:ee:ff",
		ClientId: "01:aa:bb:cc:dd:ee:ff", NextServer: "192.0.2.1",
		OptionData: kea.OptionDataV4{
			DomainNameServers:    api.SelectedMapList{"192.0.2.53"},
			Routers:              api.SelectedMapList{"192.0.2.1"},
			StaticRoutes:         "10.1.0.1,192.0.2.1;10.2.0.1,192.0.2.2",
			ClasslessStaticRoute: "10.10.0.0/16 - 192.0.2.1",
			DomainName:           "lan.example.com",
			DomainSearch:         api.SelectedMapList{"example.com"},
			NtpServers:           api.SelectedMapList{""},
			TftpServerName:       "tftp.example.com",
			BootFileName:         "pxelinux.0",
		},
	}
	model, err := convertDhcpv4ReservationStructToSchema(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(model.StaticRoutes.Elements()) != 2 || len(model.ClasslessStaticRoutes.Elements()) != 1 ||
		len(model.NTPServers.Elements()) != 0 || model.ClientId.ValueString() != in.ClientId {
		t.Fatalf("unexpected model: %+v", model)
	}
	out, err := convertDhcpv4ReservationSchemaToStruct(model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	od := out.OptionData
	if out.ClientId != in.ClientId || out.NextServer != in.NextServer || len(od.DomainNameServers) != 1 ||
		len(od.StaticRoutes) != len(in.OptionData.StaticRoutes) || od.ClasslessStaticRoute != in.OptionData.ClasslessStaticRoute ||
		od.DomainName != "lan.example.com" || od.TftpServerName != "tftp.example.com" || od.BootFileName != "pxelinux.0" {
		t.Fatalf("round trip mismatch: %+v", out)
	}
}

func TestConvertDhcpv6ReservationPrefixHwAddress(t *testing.T) {
	model, _ := convertDhcpv6ReservationStructToSchema(&kea.ReservationV6{Subnet: "s", Prefix: "2001:db8:1::/56", HwAddress: "aa:bb:cc:dd:ee:ff"})
	out, _ := convertDhcpv6ReservationSchemaToStruct(model)
	if out.Prefix != "2001:db8:1::/56" || out.HwAddress != "aa:bb:cc:dd:ee:ff" {
		t.Fatalf("round trip mismatch: %+v", out)
	}
}
