package kea_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccKeaDhcpv4SettingsResource tests the singleton Kea DHCPv4 general
// settings resource. Create is blocked, so the test starts with an import
// step. The server stays disabled so the CI VM never starts kea-dhcp4.
func TestAccKeaDhcpv4SettingsResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create is blocked with a clear error.
			{
				Config:      testAccKeaDhcpv4SettingsConfig(4000),
				ExpectError: regexp.MustCompile("Cannot Create Singleton Resource"),
			},
			// Import with the fixed ID.
			{
				Config:             testAccKeaDhcpv4SettingsConfig(4000),
				ResourceName:       "opnsense_kea_dhcpv4_settings.test",
				ImportState:        true,
				ImportStateId:      "kea_dhcpv4_settings",
				ImportStatePersist: true,
			},
			// Apply the baseline.
			{
				Config: testAccKeaDhcpv4SettingsConfig(4000),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_settings.test", "id", "kea_dhcpv4_settings"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_settings.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_settings.test", "valid_lifetime", "4000"),
				),
			},
			// Update.
			{
				Config: testAccKeaDhcpv4SettingsConfig(3600),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_settings.test", "valid_lifetime", "3600"),
				),
			},
			// Restore the default port, and check the data source.
			{
				Config: testAccKeaDhcpv4SettingsConfig(4000) + `
data "opnsense_kea_dhcpv4_settings" "test" {
  depends_on = [opnsense_kea_dhcpv4_settings.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_settings.test", "valid_lifetime", "4000"),
					resource.TestCheckResourceAttr("data.opnsense_kea_dhcpv4_settings.test", "valid_lifetime", "4000"),
					resource.TestCheckResourceAttr("data.opnsense_kea_dhcpv4_settings.test", "id", "kea_dhcpv4_settings"),
				),
			},
		},
	})
}

func testAccKeaDhcpv4SettingsConfig(validLifetime int) string {
	return fmt.Sprintf(`
resource "opnsense_kea_dhcpv4_settings" "test" {
  enabled        = false
  interfaces     = ["wan"]
  valid_lifetime = %d
}
`, validLifetime)
}
