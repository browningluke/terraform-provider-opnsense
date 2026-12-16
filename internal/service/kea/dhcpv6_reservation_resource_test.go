package kea_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestAccKeaDhcpv6ReservationResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.KeaDhcpv6PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccDhcpv6ReservationResourceConfig(
					"fd00:201::/64",
					"fd00:201::150",
					"00:03:00:01:aa:bb:cc:dd:ee:ff",
					"test-host-v6",
					"Test Kea DHCPv6 Reservation",
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair("opnsense_kea_dhcpv6_reservation.test", "subnet_id", "opnsense_kea_dhcpv6_subnet.test", "id"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_reservation.test", "ip_address", "fd00:201::150"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_reservation.test", "duid", "00:03:00:01:aa:bb:cc:dd:ee:ff"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_reservation.test", "hostname", "test-host-v6"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_reservation.test", "description", "Test Kea DHCPv6 Reservation"),
					resource.TestCheckResourceAttrSet("opnsense_kea_dhcpv6_reservation.test", "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "opnsense_kea_dhcpv6_reservation.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: testAccDhcpv6ReservationResourceConfig(
					"fd00:201::/64",
					"fd00:201::150",
					"00:03:00:01:aa:bb:cc:dd:ee:ff",
					"test-host-v6-upd",
					"Test Kea DHCPv6 Reservation Updated",
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_reservation.test", "hostname", "test-host-v6-upd"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_reservation.test", "description", "Test Kea DHCPv6 Reservation Updated"),
				),
			},
			// Delegated prefix and options
			{
				Config: testAccDhcpv6ReservationResourceFieldsConfig(true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_reservation.test", "prefix", "fd00:201:0:100::/56"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_reservation.test", "options.#", "1"),
					resource.TestCheckResourceAttrPair("opnsense_kea_dhcpv6_reservation.test", "options.0", "opnsense_kea_dhcpv6_option.test", "id"),
				),
			},
			{
				ResourceName:      "opnsense_kea_dhcpv6_reservation.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Leaving the newer attributes out keeps their values (empty plan).
			{
				Config: testAccDhcpv6ReservationResourceFieldsConfig(false),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_reservation.test", "prefix", "fd00:201:0:100::/56"),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccDhcpv6ReservationResourceConfig(subnetCIDR, ipAddress, duid, hostname, description string) string {
	return fmt.Sprintf(`
resource "opnsense_kea_dhcpv6_subnet" "test" {
  subnet      = %[1]q
  interface   = "wan"
  description = "Test subnet for DHCPv6 reservation"
}

resource "opnsense_kea_dhcpv6_reservation" "test" {
  subnet_id   = opnsense_kea_dhcpv6_subnet.test.id
  ip_address  = %[2]q
  duid        = %[3]q
  hostname    = %[4]q
  description = %[5]q
}
`, subnetCIDR, ipAddress, duid, hostname, description)
}

func testAccDhcpv6ReservationResourceFieldsConfig(withFields bool) string {
	// The reservation still uses the option without the fields: destroy it first.
	fields := `

  depends_on = [opnsense_kea_dhcpv6_option.test]`
	if withFields {
		fields = `
  prefix  = "fd00:201:0:100::/56"
  options = [opnsense_kea_dhcpv6_option.test.id]`
	}
	return fmt.Sprintf(`
resource "opnsense_kea_dhcpv6_subnet" "test" {
  subnet      = "fd00:201::/48"
  interface   = "wan"
  description = "Test subnet for DHCPv6 reservation"
}

resource "opnsense_kea_dhcpv6_option" "test" {
  code        = 23
  encoding    = "ipv6-address"
  data        = "fd00:201::53"
  description = "Test reservation option"
}

resource "opnsense_kea_dhcpv6_reservation" "test" {
  subnet_id   = opnsense_kea_dhcpv6_subnet.test.id
  ip_address  = "fd00:201::150"
  duid        = "00:03:00:01:aa:bb:cc:dd:ee:ff"
  hostname    = "test-host-v6-upd"
  description = "Test Kea DHCPv6 Reservation Updated"%s
}
`, fields)
}
