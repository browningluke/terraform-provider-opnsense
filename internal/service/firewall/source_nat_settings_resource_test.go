package firewall_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccFirewallSourceNatSettingsResource tests the singleton source NAT mode
// resource. Create is blocked, so the test starts with an import step.
func TestAccFirewallSourceNatSettingsResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create is blocked with a clear error.
			{
				Config:      testAccSourceNatSettingsConfig("automatic"),
				ExpectError: regexp.MustCompile("Cannot Create Singleton Resource"),
			},
			// Import with the fixed ID.
			{
				Config:             testAccSourceNatSettingsConfig("automatic"),
				ResourceName:       "opnsense_firewall_source_nat_settings.test",
				ImportState:        true,
				ImportStateId:      "firewall_source_nat_settings",
				ImportStatePersist: true,
			},
			// Apply the baseline.
			{
				Config: testAccSourceNatSettingsConfig("automatic"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_source_nat_settings.test", "id", "firewall_source_nat_settings"),
					resource.TestCheckResourceAttr("opnsense_firewall_source_nat_settings.test", "mode", "automatic"),
				),
			},
			// Update.
			{
				Config: testAccSourceNatSettingsConfig("hybrid"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_source_nat_settings.test", "mode", "hybrid"),
				),
			},
			// Restore the default mode, and check the data source.
			{
				Config: testAccSourceNatSettingsConfig("automatic") + `
data "opnsense_firewall_source_nat_settings" "test" {
  depends_on = [opnsense_firewall_source_nat_settings.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_source_nat_settings.test", "mode", "automatic"),
					resource.TestCheckResourceAttr("data.opnsense_firewall_source_nat_settings.test", "mode", "automatic"),
					resource.TestCheckResourceAttr("data.opnsense_firewall_source_nat_settings.test", "id", "firewall_source_nat_settings"),
				),
			},
		},
	})
}

func testAccSourceNatSettingsConfig(mode string) string {
	return fmt.Sprintf(`
resource "opnsense_firewall_source_nat_settings" "test" {
  mode = %q
}
`, mode)
}
