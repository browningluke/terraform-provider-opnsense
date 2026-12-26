package interfaces_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

const interfacesSettingsAttrs = "disable_checksum_offloading disable_segmentation_offloading disable_large_receive_offloading " +
	"vlan_hw_filter disable_ipv6 dhcp6_no_release dhcp6_debug dhcp6_duid dhcp6_ra_timeout id"

// Every update runs a networking reload, so the test only changes the DHCPv6
// client timeout and debug logging, never offloading, VLAN filtering or IPv6:
// those would touch the NIC the API is reached through. The last step puts
// the OPNsense defaults back.
func TestAccInterfacesSettingsResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccInterfacesSettingsConfig(10, false),
				ExpectError: regexp.MustCompile(`Import\s+Required`),
			},
			{
				Config:             `resource "opnsense_interfaces_settings" "test" {}`,
				ResourceName:       "opnsense_interfaces_settings.test",
				ImportState:        true,
				ImportStateId:      "interfaces_settings",
				ImportStatePersist: true,
			},
			// Unset attributes are unmanaged: an empty block plans nothing.
			{
				Config:           `resource "opnsense_interfaces_settings" "test" {}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
			},
			{
				Config: testAccInterfacesSettingsConfig(11, true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_settings.test", "id", "interfaces_settings"),
					resource.TestCheckResourceAttr("opnsense_interfaces_settings.test", "dhcp6_ra_timeout", "11"),
					resource.TestCheckResourceAttr("opnsense_interfaces_settings.test", "dhcp6_debug", "true"),
					resource.TestMatchResourceAttr("opnsense_interfaces_settings.test", "vlan_hw_filter", regexp.MustCompile(`^(enabled|disabled|default)$`)),
					testAccInterfacesSettingsDataSourcePair(),
				),
			},
			{
				Config: testAccInterfacesSettingsConfig(10, false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_settings.test", "dhcp6_ra_timeout", "10"),
					resource.TestCheckResourceAttr("opnsense_interfaces_settings.test", "dhcp6_debug", "false"),
					testAccInterfacesSettingsDataSourcePair(),
				),
			},
		},
	})
}

func testAccInterfacesSettingsDataSourcePair() resource.TestCheckFunc {
	var checks []resource.TestCheckFunc
	for _, a := range strings.Fields(interfacesSettingsAttrs) {
		checks = append(checks, resource.TestCheckResourceAttrPair("data.opnsense_interfaces_settings.test", a, "opnsense_interfaces_settings.test", a))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}

func testAccInterfacesSettingsConfig(raTimeout int, debug bool) string {
	return fmt.Sprintf(`
resource "opnsense_interfaces_settings" "test" {
  dhcp6_ra_timeout = %d
  dhcp6_debug      = %t
}

data "opnsense_interfaces_settings" "test" {
  depends_on = [opnsense_interfaces_settings.test]
}
`, raTimeout, debug)
}
