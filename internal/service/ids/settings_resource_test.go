package ids_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The test VM has OPNsense's defaults with IDS disabled; the test never
// enables it, and the last step puts the defaults back.
func TestAccIDSSettingsResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_ids_settings" "test" {}`,
				ResourceName:       "opnsense_ids_settings.test",
				ImportState:        true,
				ImportStateId:      "ids_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccIDSSettingsConfig(`
  mode                = "divert"
  divert_listeners    = 2
  home_networks       = ["192.0.2.0/24", "198.51.100.0/24"]
  default_packet_size = 1514
  pattern_matcher     = "ac"
  syslog              = true
  syslog_verbosity    = "v"
  log_rotate          = "D0"
  log_save_count      = 10
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "mode", "divert"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "divert_listeners", "2"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "home_networks.#", "2"),
					resource.TestCheckTypeSetElemAttr("opnsense_ids_settings.test", "home_networks.*", "198.51.100.0/24"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "default_packet_size", "1514"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "pattern_matcher", "ac"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "syslog", "true"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "syslog_verbosity", "v"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "log_rotate", "D0"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "log_save_count", "10"),
					// Unset attributes keep the firewall's value.
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "promiscuous", "false"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "interfaces.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_ids_settings.test", "interfaces.*", "wan"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "syslog_eve", "false"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "log_payload", "false"),
					testAccIDSSettingsDataSourcePairs(),
				),
			},
			{
				Config: testAccIDSSettingsConfig(`
  mode                = "pcap"
  divert_listeners    = 1
  home_networks       = ["192.168.0.0/16", "10.0.0.0/8", "172.16.0.0/12"]
  default_packet_size = -1
  pattern_matcher     = ""
  syslog              = false
  syslog_verbosity    = ""
  log_rotate          = "W0D23"
  log_save_count      = 4
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "mode", "pcap"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "home_networks.#", "3"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "default_packet_size", "-1"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "pattern_matcher", ""),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "log_rotate", "W0D23"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "log_save_count", "4"),
					testAccIDSSettingsDataSourcePairs(),
				),
			},
		},
	})
}

func TestAccIDSSettingsResource_CreateBlocked(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_ids_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}

func testAccIDSSettingsDataSourcePairs() resource.TestCheckFunc {
	var checks []resource.TestCheckFunc
	for _, attr := range []string{"id", "enabled", "mode", "divert_listeners", "promiscuous", "interfaces.#", "home_networks.#",
		"default_packet_size", "pattern_matcher", "syslog", "syslog_eve", "syslog_verbosity", "log_rotate", "log_save_count", "log_payload"} {
		checks = append(checks, resource.TestCheckResourceAttrPair("data.opnsense_ids_settings.test", attr, "opnsense_ids_settings.test", attr))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}

func testAccIDSSettingsConfig(attrs string) string {
	return fmt.Sprintf(`
resource "opnsense_ids_settings" "test" {%s}

data "opnsense_ids_settings" "test" {
  depends_on = [opnsense_ids_settings.test]
}
`, attrs)
}
