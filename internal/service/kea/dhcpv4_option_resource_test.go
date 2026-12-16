package kea_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccKeaDhcpv4OptionResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing, referenced from a subnet
			{
				Config: testAccKeaDhcpv4OptionConfig("0104c0000201", false, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("opnsense_kea_dhcpv4_option.test", "id"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_option.test", "code", "43"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_option.test", "encoding", "hex"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_option.test", "data", "0104c0000201"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_option.test", "force", "false"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_option.test", "match_code", "-1"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "options.#", "1"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "allocator", ""),
					resource.TestCheckTypeSetElemAttrPair("opnsense_kea_dhcpv4_subnet.test", "options.*", "opnsense_kea_dhcpv4_option.test", "id"),
					resource.TestCheckTypeSetElemAttrPair("opnsense_kea_dhcpv4_reservation.test", "options.*", "opnsense_kea_dhcpv4_option.test", "id"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_reservation.test", "mac_address", "aa:bb:cc:dd:ee:10"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_reservation.test", "ntp_servers.#", "1"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_reservation.test", "classless_static_routes.#", "1"),
					resource.TestCheckResourceAttr("data.opnsense_kea_dhcpv4_option.test", "description", "tf test option 43"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "opnsense_kea_dhcpv4_option.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing (add a match condition)
			{
				Config: testAccKeaDhcpv4OptionConfig("0104c0000202", true, "ubnt"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_option.test", "data", "0104c0000202"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_option.test", "force", "true"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_option.test", "match_code", "60"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_option.test", "match_encoding", "string"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_option.test", "match_data", "ubnt"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "allocator", "random"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccKeaDhcpv4OptionConfig(data string, force bool, matchData string) string {
	allocator := ""
	if force {
		allocator = "random"
	}
	match := ""
	if matchData != "" {
		match = fmt.Sprintf(`
  match_code     = 60
  match_encoding = "string"
  match_data     = %q`, matchData)
	}
	return fmt.Sprintf(`
resource "opnsense_kea_dhcpv4_option" "test" {
  code        = 43
  data        = %[1]q
  force       = %[2]t
  description = "tf test option 43"%[3]s
}

resource "opnsense_kea_dhcpv4_subnet" "test" {
  subnet      = "192.168.203.0/24"
  options     = [opnsense_kea_dhcpv4_option.test.id]
  allocator   = %[4]q
  description = "tf test subnet with option"
}

resource "opnsense_kea_dhcpv4_reservation" "test" {
  subnet_id   = opnsense_kea_dhcpv4_subnet.test.id
  ip_address  = "192.168.203.10"
  mac_address = "aa:bb:cc:dd:ee:10"
  ntp_servers = ["192.168.203.1"]
  classless_static_routes = [
    { destination_network = "10.10.0.0/16", router_ip = "192.168.203.1" },
  ]
  options     = [opnsense_kea_dhcpv4_option.test.id]
  description = "tf test reservation with option"
}

data "opnsense_kea_dhcpv4_option" "test" {
  id = opnsense_kea_dhcpv4_option.test.id
}
`, data, force, match, allocator)
}
