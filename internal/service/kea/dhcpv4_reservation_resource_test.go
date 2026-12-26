package kea_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestAccKeaDhcpv4ReservationResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccDhcpv4ReservationResourceConfig(
					"192.168.201.0/24",
					"192.168.201.150",
					"aa:bb:cc:dd:ee:ff",
					"test-host",
					"Test Kea DHCPv4 Reservation",
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair("opnsense_kea_dhcpv4_reservation.test", "subnet_id", "opnsense_kea_dhcpv4_subnet.test", "id"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_reservation.test", "ip_address", "192.168.201.150"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_reservation.test", "mac_address", "aa:bb:cc:dd:ee:ff"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_reservation.test", "hostname", "test-host"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_reservation.test", "description", "Test Kea DHCPv4 Reservation"),
					resource.TestCheckResourceAttrSet("opnsense_kea_dhcpv4_reservation.test", "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "opnsense_kea_dhcpv4_reservation.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: testAccDhcpv4ReservationResourceConfig(
					"192.168.201.0/24",
					"192.168.201.150",
					"aa:bb:cc:dd:ee:ff",
					"test-host-upd",
					"Test Kea DHCPv4 Reservation Updated",
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_reservation.test", "hostname", "test-host-upd"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_reservation.test", "description", "Test Kea DHCPv4 Reservation Updated"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccDhcpv4ReservationResourceConfig(subnetCIDR, ipAddress, macAddress, hostname, description string) string {
	return fmt.Sprintf(`
resource "opnsense_kea_dhcpv4_subnet" "test" {
  subnet      = %[1]q
  description = "Test subnet for DHCPv4 reservation"
}

resource "opnsense_kea_dhcpv4_reservation" "test" {
  subnet_id   = opnsense_kea_dhcpv4_subnet.test.id
  ip_address  = %[2]q
  mac_address = %[3]q
  hostname    = %[4]q
  description = %[5]q
}
`, subnetCIDR, ipAddress, macAddress, hostname, description)
}

// The attributes added after v0.28: unset keeps the firewall's value, so
// dropping them from config plans nothing.
func TestAccKeaDhcpv4ReservationResource_Fields(t *testing.T) {
	const res = "opnsense_kea_dhcpv4_reservation.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDhcpv4ReservationFieldsConfig("", `
  client_id               = "01:aa:bb:cc:dd:ee:02"
  next_server             = "192.168.213.5"
  options                 = [opnsense_kea_dhcpv4_option.test.id]
  routers                 = ["192.168.213.1"]
  static_routes           = [{ destination_ip = "198.51.100.10", router_ip = "192.168.213.1" }]
  classless_static_routes = [{ destination_network = "198.51.100.0/24", router_ip = "192.168.213.1" }]
  dns_servers             = ["192.0.2.53"]
  domain_name             = "res.example.org"
  domain_search           = ["c.example.org", "a.example.org"]
  ntp_servers             = ["192.0.2.123"]
  time_servers            = ["192.0.2.37"]
  tftp_server             = "192.168.213.5"
  tftp_bootfile           = "pxelinux.0"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "client_id", "01:aa:bb:cc:dd:ee:02"),
					resource.TestCheckResourceAttr(res, "mac_address", ""),
					resource.TestCheckResourceAttr(res, "next_server", "192.168.213.5"),
					resource.TestCheckResourceAttrPair(res, "options.0", "opnsense_kea_dhcpv4_option.test", "id"),
					resource.TestCheckResourceAttr(res, "routers.#", "1"),
					resource.TestCheckResourceAttr(res, "static_routes.0.destination_ip", "198.51.100.10"),
					resource.TestCheckResourceAttr(res, "classless_static_routes.0.destination_network", "198.51.100.0/24"),
					resource.TestCheckResourceAttr(res, "dns_servers.#", "1"),
					resource.TestCheckResourceAttr(res, "domain_name", "res.example.org"),
					resource.TestCheckResourceAttr(res, "domain_search.0", "c.example.org"),
					resource.TestCheckResourceAttr(res, "domain_search.1", "a.example.org"),
					resource.TestCheckResourceAttr(res, "ntp_servers.#", "1"),
					resource.TestCheckResourceAttr(res, "time_servers.#", "1"),
					resource.TestCheckResourceAttr(res, "tftp_server", "192.168.213.5"),
					resource.TestCheckResourceAttr(res, "tftp_bootfile", "pxelinux.0"),
					checkDataSourcePairs("opnsense_kea_dhcpv4_reservation", "client_id", "next_server", "options.#", "routers.#", "static_routes.#",
						"classless_static_routes.#", "dns_servers.#", "domain_name", "domain_search.#", "domain_search.0", "ntp_servers.#",
						"time_servers.#", "tftp_server", "tftp_bootfile"),
				),
			},
			{ResourceName: res, ImportState: true, ImportStateVerify: true},
			{
				Config: testAccDhcpv4ReservationFieldsConfig("aa:bb:cc:dd:ee:02", `
  client_id               = ""
  next_server             = ""
  options                 = []
  routers                 = []
  static_routes           = []
  classless_static_routes = []
  dns_servers             = []
  domain_name             = ""
  domain_search           = []
  ntp_servers             = []
  time_servers            = []
  tftp_server             = ""
  tftp_bootfile           = ""`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "client_id", ""),
					resource.TestCheckResourceAttr(res, "options.#", "0"),
					resource.TestCheckResourceAttr(res, "static_routes.#", "0"),
					resource.TestCheckResourceAttr(res, "classless_static_routes.#", "0"),
					resource.TestCheckResourceAttr(res, "domain_search.#", "0"),
					resource.TestCheckResourceAttr(res, "tftp_bootfile", ""),
				),
			},
			{
				Config:           testAccDhcpv4ReservationFieldsConfig("aa:bb:cc:dd:ee:02", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
			},
		},
	})
}

func testAccDhcpv4ReservationFieldsConfig(mac, fields string) string {
	return fmt.Sprintf(`
resource "opnsense_kea_dhcpv4_option" "test" {
  code        = 43
  data        = "0104c0000201"
  description = "tf-acc kea reservation fields option"
}

resource "opnsense_kea_dhcpv4_subnet" "test" {
  subnet      = "192.168.213.0/24"
  description = "tf-acc kea reservation fields"
}

resource "opnsense_kea_dhcpv4_reservation" "test" {
  subnet_id   = opnsense_kea_dhcpv4_subnet.test.id
  ip_address  = "192.168.213.10"
  mac_address = %q
  description = "tf-acc kea reservation fields"%s
}
`, mac, fields) + dataSourceConfig("opnsense_kea_dhcpv4_reservation")
}
