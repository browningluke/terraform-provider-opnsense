package kea_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The CI VM only has wan; the subnet is static so no tracked prefix is needed.
func TestAccKeaDhcpv6OptionResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.KeaDhcpv6PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccKeaDhcpv6OptionConfig("2001:db8::53", false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("opnsense_kea_dhcpv6_option.test", "id"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_option.test", "code", "23"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_option.test", "encoding", "ipv6-address"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_option.test", "match_code", "-1"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "options.#", "1"),
					resource.TestCheckTypeSetElemAttrPair("opnsense_kea_dhcpv6_subnet.test", "options.*", "opnsense_kea_dhcpv6_option.test", "id"),
					resource.TestCheckTypeSetElemAttrPair("opnsense_kea_dhcpv6_reservation.test", "options.*", "opnsense_kea_dhcpv6_option.test", "id"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_reservation.test", "duid", "00:01:00:01:2a:2b:2c:2d:aa:bb:cc:dd:ee:10"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_reservation.test", "prefix", ""),
					resource.TestCheckResourceAttr("data.opnsense_kea_dhcpv6_option.test", "description", "tf test option 23"),
				),
			},
			{
				ResourceName:      "opnsense_kea_dhcpv6_option.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccKeaDhcpv6OptionConfig("2001:db8::54", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_option.test", "data", "2001:db8::54"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_option.test", "force", "true"),
				),
			},
		},
	})
}

func testAccKeaDhcpv6OptionConfig(data string, force bool) string {
	return fmt.Sprintf(`
resource "opnsense_kea_dhcpv6_option" "test" {
  code        = 23
  encoding    = "ipv6-address"
  data        = %[1]q
  force       = %[2]t
  description = "tf test option 23"
}

resource "opnsense_kea_dhcpv6_subnet" "test" {
  subnet      = "fd00:203::/64"
  interface   = "wan"
  options     = [opnsense_kea_dhcpv6_option.test.id]
  description = "tf test subnet with option"
}

resource "opnsense_kea_dhcpv6_reservation" "test" {
  subnet_id   = opnsense_kea_dhcpv6_subnet.test.id
  ip_address  = "fd00:203::10"
  duid        = "00:01:00:01:2a:2b:2c:2d:aa:bb:cc:dd:ee:10"
  options     = [opnsense_kea_dhcpv6_option.test.id]
  description = "tf test reservation with option"
}

data "opnsense_kea_dhcpv6_option" "test" {
  id = opnsense_kea_dhcpv6_option.test.id
}
`, data, force)
}
