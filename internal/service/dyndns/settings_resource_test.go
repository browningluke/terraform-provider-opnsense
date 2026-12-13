package dyndns_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Skips when os-ddclient is not installed (the CI VM runs a stock image).
func TestAccDyndnsSettingsResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PluginPreCheck(t, "os-ddclient", "/api/dyndns/settings/get") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccDyndnsSettingsConfig(300),
				ExpectError: regexp.MustCompile("Cannot Create Singleton Resource"),
			},
			{
				Config:             testAccDyndnsSettingsConfig(300),
				ResourceName:       "opnsense_dyndns_settings.test",
				ImportState:        true,
				ImportStateId:      "dyndns_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccDyndnsSettingsConfig(301),
				Check:  resource.TestCheckResourceAttr("opnsense_dyndns_settings.test", "daemon_delay", "301"),
			},
			{
				Config: testAccDyndnsSettingsConfig(300),
				Check:  resource.TestCheckResourceAttr("opnsense_dyndns_settings.test", "daemon_delay", "300"),
			},
		},
	})
}

func testAccDyndnsSettingsConfig(delay int) string {
	return fmt.Sprintf(`
resource "opnsense_dyndns_settings" "test" {
  enabled      = false
  daemon_delay = %d
}
`, delay)
}
