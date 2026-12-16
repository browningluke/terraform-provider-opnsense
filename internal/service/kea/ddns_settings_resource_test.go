package kea_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccKeaDdnsSettingsResource tests the singleton Kea DDNS settings
// resource. Create is blocked, so the test starts with an import step. The
// service stays disabled throughout so the CI VM never starts kea-dhcp-ddns.
func TestAccKeaDdnsSettingsResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.MinVersionPreCheck(t, "26.7") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create is blocked with a clear error.
			{
				Config:      testAccKeaDdnsSettingsConfig(53001),
				ExpectError: regexp.MustCompile("Cannot Create Singleton Resource"),
			},
			// Import with the fixed ID.
			{
				Config:             testAccKeaDdnsSettingsConfig(53001),
				ResourceName:       "opnsense_kea_ddns_settings.test",
				ImportState:        true,
				ImportStateId:      "kea_ddns_settings",
				ImportStatePersist: true,
			},
			// Apply the baseline.
			{
				Config: testAccKeaDdnsSettingsConfig(53001),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_ddns_settings.test", "id", "kea_ddns_settings"),
					resource.TestCheckResourceAttr("opnsense_kea_ddns_settings.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_kea_ddns_settings.test", "server_ip", "127.0.0.1"),
					resource.TestCheckResourceAttr("opnsense_kea_ddns_settings.test", "server_port", "53001"),
				),
			},
			// Update.
			{
				Config: testAccKeaDdnsSettingsConfig(53002),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_ddns_settings.test", "server_port", "53002"),
				),
			},
			// Restore the default port, and check the data source.
			{
				Config: testAccKeaDdnsSettingsConfig(53001) + `
data "opnsense_kea_ddns_settings" "test" {
  depends_on = [opnsense_kea_ddns_settings.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_ddns_settings.test", "server_port", "53001"),
					resource.TestCheckResourceAttr("data.opnsense_kea_ddns_settings.test", "server_port", "53001"),
					resource.TestCheckResourceAttr("data.opnsense_kea_ddns_settings.test", "id", "kea_ddns_settings"),
				),
			},
		},
	})
}

func testAccKeaDdnsSettingsConfig(port int) string {
	return fmt.Sprintf(`
resource "opnsense_kea_ddns_settings" "test" {
  enabled     = false
  server_ip   = "127.0.0.1"
  server_port = %d
}
`, port)
}
