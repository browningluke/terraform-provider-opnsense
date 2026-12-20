package caddy_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// caddyPreCheck skips without TF_ACC and without the os-caddy plugin.
func caddyPreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-caddy", "/api/caddy/general/get")
}

func TestAccCaddySettingsResource(t *testing.T) {
	caddyPreCheck(t)

	config := func(grace int, versions, runAs string, httpPort, httpsPort int, logLevel string) string {
		return fmt.Sprintf(`
resource "opnsense_caddy_settings" "test" {
  grace_period  = %d
  http_versions = %s
  run_as        = %q
  http_port     = %d
  https_port    = %d
  log_level     = %q
}

data "opnsense_caddy_settings" "test" {
  depends_on = [opnsense_caddy_settings.test]
}
`, grace, versions, runAs, httpPort, httpsPort, logLevel)
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_caddy_settings" "test" {}`,
				ResourceName:       "opnsense_caddy_settings.test",
				ImportState:        true,
				ImportStateId:      "caddy_settings",
				ImportStatePersist: true,
			},
			{
				// The www user needs ports 1024 and above.
				Config: config(15, `["h1", "h2", "h3"]`, "www", 18080, 18081, "WARN"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_caddy_settings.test", "grace_period", "15"),
					resource.TestCheckResourceAttr("opnsense_caddy_settings.test", "http_versions.#", "3"),
					resource.TestCheckResourceAttr("opnsense_caddy_settings.test", "run_as", "www"),
					resource.TestCheckResourceAttr("opnsense_caddy_settings.test", "https_port", "18081"),
					// Unset attributes keep the firewall's value.
					resource.TestCheckResourceAttr("opnsense_caddy_settings.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_caddy_settings.test", "log_access_json_keep_days", "10"),
					resource.TestCheckResourceAttr("data.opnsense_caddy_settings.test", "run_as", "www"),
					resource.TestCheckResourceAttr("data.opnsense_caddy_settings.test", "log_level", "WARN"),
				),
			},
			{
				// Back to the plugin defaults.
				Config: config(10, `["h1", "h2"]`, "root", -1, -1, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_caddy_settings.test", "run_as", "root"),
					resource.TestCheckResourceAttr("opnsense_caddy_settings.test", "http_port", "-1"),
					resource.TestCheckResourceAttr("opnsense_caddy_settings.test", "https_port", "-1"),
					resource.TestCheckResourceAttr("opnsense_caddy_settings.test", "log_level", ""),
				),
			},
		},
	})
}

func TestAccCaddySettingsResource_CreateBlocked(t *testing.T) {
	caddyPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_caddy_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}
