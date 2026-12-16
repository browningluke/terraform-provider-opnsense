package nodeexporter_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccNodeExporterSettingsResource tests the singleton node exporter settings.
// Create is blocked, so the test starts with an import step. The exporter stays
// disabled (nothing listens on the test VM). Skips when os-node_exporter is not
// installed.
func TestAccNodeExporterSettingsResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PluginPreCheck(t, "os-node_exporter", "/api/nodeexporter/general/get") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccNodeExporterSettingsConfig("0.0.0.0", 9100, false),
				ExpectError: regexp.MustCompile("Cannot Create Singleton Resource"),
			},
			{
				Config:             testAccNodeExporterSettingsConfig("0.0.0.0", 9100, false),
				ResourceName:       "opnsense_node_exporter_settings.test",
				ImportState:        true,
				ImportStateId:      "node_exporter_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccNodeExporterSettingsConfig("0.0.0.0", 9100, false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_node_exporter_settings.test", "id", "node_exporter_settings"),
					resource.TestCheckResourceAttr("opnsense_node_exporter_settings.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_node_exporter_settings.test", "listen_port", "9100"),
					resource.TestCheckResourceAttr("opnsense_node_exporter_settings.test", "collector_cpu", "true"),
					resource.TestCheckResourceAttr("opnsense_node_exporter_settings.test", "collector_ntp", "false"),
					resource.TestCheckResourceAttr("data.opnsense_node_exporter_settings.test", "listen_address", "0.0.0.0"),
				),
			},
			{
				ResourceName:      "opnsense_node_exporter_settings.test",
				ImportState:       true,
				ImportStateId:     "node_exporter_settings",
				ImportStateVerify: true,
			},
			{
				Config: testAccNodeExporterSettingsConfig("127.0.0.1", 9199, true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_node_exporter_settings.test", "listen_address", "127.0.0.1"),
					resource.TestCheckResourceAttr("opnsense_node_exporter_settings.test", "listen_port", "9199"),
					resource.TestCheckResourceAttr("opnsense_node_exporter_settings.test", "collector_ntp", "true"),
				),
			},
			{
				Config: testAccNodeExporterSettingsConfig("0.0.0.0", 9100, false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_node_exporter_settings.test", "listen_port", "9100"),
					resource.TestCheckResourceAttr("opnsense_node_exporter_settings.test", "collector_ntp", "false"),
				),
			},
		},
	})
}

func testAccNodeExporterSettingsConfig(address string, port int, ntp bool) string {
	return fmt.Sprintf(`
resource "opnsense_node_exporter_settings" "test" {
  enabled              = false
  listen_address       = %q
  listen_port          = %d
  collector_cpu        = true
  collector_filesystem = true
  collector_meminfo    = true
  collector_netdev     = true
  collector_ntp        = %t
}

data "opnsense_node_exporter_settings" "test" {
  depends_on = [opnsense_node_exporter_settings.test]
}
`, address, port, ntp)
}
