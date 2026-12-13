package interfaces_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccInterfacesSettingsResource tests the singleton global interface
// settings resource. Create is blocked, so the test starts with an import step.
// Every update runs a networking reload on the CI VM.
func TestAccInterfacesSettingsResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create is blocked with a clear error.
			{
				Config:      testAccInterfacesSettingsConfig(10),
				ExpectError: regexp.MustCompile("Cannot Create Singleton Resource"),
			},
			// Import with the fixed ID.
			{
				Config:             testAccInterfacesSettingsConfig(10),
				ResourceName:       "opnsense_interfaces_settings.test",
				ImportState:        true,
				ImportStateId:      "interfaces_settings",
				ImportStatePersist: true,
			},
			// Apply the baseline.
			{
				Config: testAccInterfacesSettingsConfig(10),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_settings.test", "id", "interfaces_settings"),
					resource.TestCheckResourceAttr("opnsense_interfaces_settings.test", "disable_checksum_offloading", "true"),
					resource.TestCheckResourceAttr("opnsense_interfaces_settings.test", "disable_vlan_hw_filter", "2"),
					resource.TestCheckResourceAttr("opnsense_interfaces_settings.test", "disable_ipv6", "false"),
					resource.TestCheckResourceAttr("opnsense_interfaces_settings.test", "dhcp6_ra_timeout", "10"),
				),
			},
			// Update.
			{
				Config: testAccInterfacesSettingsConfig(11),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_settings.test", "dhcp6_ra_timeout", "11"),
				),
			},
			// Restore the default timeout, and check the data source.
			{
				Config: testAccInterfacesSettingsConfig(10) + `
data "opnsense_interfaces_settings" "test" {
  depends_on = [opnsense_interfaces_settings.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_settings.test", "dhcp6_ra_timeout", "10"),
					resource.TestCheckResourceAttr("data.opnsense_interfaces_settings.test", "dhcp6_ra_timeout", "10"),
					resource.TestCheckResourceAttr("data.opnsense_interfaces_settings.test", "id", "interfaces_settings"),
				),
			},
		},
	})
}

func testAccInterfacesSettingsConfig(raTimeout int) string {
	return fmt.Sprintf(`
resource "opnsense_interfaces_settings" "test" {
  disable_checksum_offloading      = true
  disable_segmentation_offloading  = true
  disable_large_receive_offloading = true
  disable_vlan_hw_filter           = "2"
  dhcp6_ra_timeout                 = %d
}
`, raTimeout)
}
