package bind_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccBindSettingsResource tests the singleton BIND settings resource.
// Create is blocked, so the test starts with an import step. BIND stays
// disabled throughout. Skips when os-bind is not installed.
func TestAccBindSettingsResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PluginPreCheck(t, "os-bind", "/api/bind/general/get") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccBindSettingsConfig(5, ""),
				ExpectError: regexp.MustCompile("Cannot Create Singleton Resource"),
			},
			{
				Config:             testAccBindSettingsConfig(5, ""),
				ResourceName:       "opnsense_bind_settings.test",
				ImportState:        true,
				ImportStateId:      "bind_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccBindSettingsConfig(5, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "id", "bind_settings"),
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "log_size", "5"),
					resource.TestCheckNoResourceAttr("opnsense_bind_settings.test", "rndc_secret_wo"),
				),
			},
			// Update, and push a new RNDC secret through the write-only attribute.
			{
				Config: testAccBindSettingsConfig(6, `
  rndc_secret_wo         = "dGVycmFmb3JtLWFjY2VwdGFuY2UtdGVzdC1zZWNyZXQ="
  rndc_secret_wo_version = 1`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "log_size", "6"),
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "rndc_secret_wo_version", "1"),
					resource.TestCheckNoResourceAttr("opnsense_bind_settings.test", "rndc_secret_wo"),
				),
			},
			{
				Config: testAccBindSettingsConfig(5, "") + `
data "opnsense_bind_settings" "test" {
  depends_on = [opnsense_bind_settings.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.opnsense_bind_settings.test", "log_size", "5"),
					resource.TestCheckResourceAttr("data.opnsense_bind_settings.test", "id", "bind_settings"),
				),
			},
		},
	})
}

func testAccBindSettingsConfig(logSize int, extra string) string {
	return fmt.Sprintf(`
resource "opnsense_bind_settings" "test" {
  enabled  = false
  log_size = %d%s
}
`, logSize, extra)
}
