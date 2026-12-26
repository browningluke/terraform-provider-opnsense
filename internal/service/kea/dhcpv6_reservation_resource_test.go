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

// The attributes added after v0.28: unset keeps the firewall's value, so
// dropping them from config plans nothing.
func TestAccKeaDhcpv6ReservationResource_Fields(t *testing.T) {
	const res = "opnsense_kea_dhcpv6_reservation.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.KeaDhcpv6PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDhcpv6ReservationFieldsConfig("00:03:00:01:aa:bb:cc:dd:ee:03", `
  prefix  = "fd00:214:0:100::/56"
  options = [opnsense_kea_dhcpv6_option.test.id]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "duid", "00:03:00:01:aa:bb:cc:dd:ee:03"),
					resource.TestCheckResourceAttr(res, "hw_address", ""),
					resource.TestCheckResourceAttr(res, "prefix", "fd00:214:0:100::/56"),
					resource.TestCheckResourceAttrPair(res, "options.0", "opnsense_kea_dhcpv6_option.test", "id"),
					checkDataSourcePairs("opnsense_kea_dhcpv6_reservation", "duid", "hw_address", "prefix", "options.#"),
				),
			},
			{ResourceName: res, ImportState: true, ImportStateVerify: true},
			{
				Config: testAccDhcpv6ReservationFieldsConfig("", `
  hw_address = "aa:bb:cc:dd:ee:03"
  prefix     = ""
  options    = []`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "duid", ""),
					resource.TestCheckResourceAttr(res, "hw_address", "aa:bb:cc:dd:ee:03"),
					resource.TestCheckResourceAttr(res, "prefix", ""),
					resource.TestCheckResourceAttr(res, "options.#", "0"),
				),
			},
			{
				Config:           testAccDhcpv6ReservationFieldsConfig("", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
			},
		},
	})
}

func testAccDhcpv6ReservationFieldsConfig(duid, fields string) string {
	return fmt.Sprintf(`
resource "opnsense_kea_dhcpv6_option" "test" {
  code        = 23
  encoding    = "ipv6-address"
  data        = "2001:db8::53"
  description = "tf-acc kea v6 reservation fields option"
}

resource "opnsense_kea_dhcpv6_subnet" "test" {
  subnet      = "fd00:214::/48"
  interface   = "wan"
  description = "tf-acc kea v6 reservation fields"
}

resource "opnsense_kea_dhcpv6_reservation" "test" {
  subnet_id   = opnsense_kea_dhcpv6_subnet.test.id
  ip_address  = "fd00:214::10"
  duid        = %q
  description = "tf-acc kea v6 reservation fields"%s
}
`, duid, fields) + dataSourceConfig("opnsense_kea_dhcpv6_reservation")
}
