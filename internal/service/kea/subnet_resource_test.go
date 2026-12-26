package kea_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// opnsense_kea_subnet doesn't model the newer fields; its updates must keep
// what opnsense_kea_dhcpv4_subnet (or the GUI) set on the same subnet. The
// non-empty plan check after step 3 catches a cleared field.
func TestAccKeaSubnetResource_KeepsUnmodelledFields(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: testAccKeaSubnetDeprecatedConfig("first", false)},
			{Config: testAccKeaSubnetDeprecatedConfig("first", true)},
			{
				Config: testAccKeaSubnetDeprecatedConfig("second", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_subnet.test", "description", "second"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.other", "allocator", "random"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.other", "valid_lifetime", "3600"),
				),
			},
			{Config: testAccKeaSubnetDeprecatedConfig("second", false) + `
removed {
  from = opnsense_kea_dhcpv4_subnet.other
  lifecycle {
    destroy = false
  }
}
`},
		},
	})
}

func testAccKeaSubnetDeprecatedConfig(description string, other bool) string {
	cfg := fmt.Sprintf(`
resource "opnsense_kea_subnet" "test" {
  subnet      = "192.168.215.0/24"
  description = %q
}
`, description)
	if other {
		cfg += fmt.Sprintf(`
import {
  to = opnsense_kea_dhcpv4_subnet.other
  id = opnsense_kea_subnet.test.id
}

resource "opnsense_kea_dhcpv4_subnet" "other" {
  subnet         = "192.168.215.0/24"
  description    = %q
  valid_lifetime = 3600
  allocator      = "random"

  lifecycle {
    ignore_changes = [description]
  }
}
`, description)
	}
	return cfg
}
