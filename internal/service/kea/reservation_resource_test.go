package kea_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// opnsense_kea_reservation doesn't model the newer fields (it leaves them
// nil in the client struct); its updates must keep what
// opnsense_kea_dhcpv4_reservation (or the GUI) set on the same reservation. The non-empty plan check after step 3 catches a cleared field.
func TestAccKeaReservationResource_KeepsUnmodelledFields(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: testAccKeaReservationDeprecatedConfig("first", false)},
			{Config: testAccKeaReservationDeprecatedConfig("first", true)},
			{
				Config: testAccKeaReservationDeprecatedConfig("second", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_reservation.test", "description", "second"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_reservation.other", "next_server", "192.168.216.5"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_reservation.other", "domain_name", "res.example.org"),
				),
			},
			{Config: testAccKeaReservationDeprecatedConfig("second", false) + `
removed {
  from = opnsense_kea_dhcpv4_reservation.other
  lifecycle {
    destroy = false
  }
}
`},
		},
	})
}

func testAccKeaReservationDeprecatedConfig(description string, other bool) string {
	cfg := fmt.Sprintf(`
resource "opnsense_kea_dhcpv4_subnet" "test" {
  subnet      = "192.168.216.0/24"
  description = "tf-acc kea deprecated reservation"
}

resource "opnsense_kea_reservation" "test" {
  subnet_id   = opnsense_kea_dhcpv4_subnet.test.id
  ip_address  = "192.168.216.10"
  mac_address = "aa:bb:cc:dd:ee:04"
  description = %q
}
`, description)
	if other {
		cfg += `
import {
  to = opnsense_kea_dhcpv4_reservation.other
  id = opnsense_kea_reservation.test.id
}

resource "opnsense_kea_dhcpv4_reservation" "other" {
  subnet_id   = opnsense_kea_dhcpv4_subnet.test.id
  ip_address  = "192.168.216.10"
  mac_address = "aa:bb:cc:dd:ee:04"
  next_server = "192.168.216.5"
  domain_name = "res.example.org"

  lifecycle {
    ignore_changes = [description]
  }
}
`
	}
	return cfg
}
