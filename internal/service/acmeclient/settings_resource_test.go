package acmeclient_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// acmePreCheck skips without TF_ACC and without the os-acme-client plugin.
func acmePreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-acme-client", "/api/acmeclient/settings/get")
}

// The plugin stays disabled: enabling it would start its challenge web server
// and add a renewal cron job on the shared test instance.
func TestAccAcmeClientSettingsResource(t *testing.T) {
	acmePreCheck(t)

	config := func(logLevel string, timeout, port, tlsPort int) string {
		return fmt.Sprintf(`
resource "opnsense_acmeclient_settings" "test" {
  enabled             = false
  haproxy_integration = false
  log_level           = %q
  restart_timeout     = %d
  challenge_port      = %d
  tls_challenge_port  = %d
}

data "opnsense_acmeclient_settings" "test" {
  depends_on = [opnsense_acmeclient_settings.test]
}
`, logLevel, timeout, port, tlsPort)
	}
	pair := func(attr string) resource.TestCheckFunc {
		return resource.TestCheckResourceAttrPair("data.opnsense_acmeclient_settings.test", attr, "opnsense_acmeclient_settings.test", attr)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_acmeclient_settings" "test" {}`,
				ResourceName:       "opnsense_acmeclient_settings.test",
				ImportState:        true,
				ImportStateId:      "acmeclient_settings",
				ImportStatePersist: true,
			},
			{
				Config: config("debug", 300, 43590, 43591),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_acmeclient_settings.test", "id", "acmeclient_settings"),
					resource.TestCheckResourceAttr("opnsense_acmeclient_settings.test", "log_level", "debug"),
					resource.TestCheckResourceAttr("opnsense_acmeclient_settings.test", "restart_timeout", "300"),
					resource.TestCheckResourceAttr("opnsense_acmeclient_settings.test", "challenge_port", "43590"),
					resource.TestCheckResourceAttr("opnsense_acmeclient_settings.test", "tls_challenge_port", "43591"),
					resource.TestCheckResourceAttrSet("opnsense_acmeclient_settings.test", "auto_renewal"),
					pair("enabled"), pair("auto_renewal"), pair("log_level"), pair("restart_timeout"),
					pair("challenge_port"), pair("tls_challenge_port"), pair("haproxy_integration"),
				),
			},
			{
				ResourceName:      "opnsense_acmeclient_settings.test",
				ImportState:       true,
				ImportStateId:     "acmeclient_settings",
				ImportStateVerify: true,
			},
			// Restore the plugin's defaults.
			{
				Config: config("normal", 600, 43580, 43581),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_acmeclient_settings.test", "log_level", "normal"),
					resource.TestCheckResourceAttr("opnsense_acmeclient_settings.test", "challenge_port", "43580"),
				),
			},
		},
	})
}

func TestAccAcmeClientSettingsResource_CreateBlocked(t *testing.T) {
	acmePreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_acmeclient_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}
