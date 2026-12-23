package firewallmap_test

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// os-firewall-map is third-party (DashboardPlus repository), so the CI image
// doesn't have it and these tests skip there.
func firewallmapPreCheck(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-firewall-map", "/api/firewallmap/settings/get")
}

const firewallmapAttrs = "geolocation_provider discover_external_ip latitude longitude ipv6_home crowdsec threat_lists.# country_sets.# " +
	"operational_sets.# carp_backup_view ranking_profile record_threats blocklist_aliases audit_log update_days interval_min interval_max " +
	"helper_memory max_flows id"

// The test VM runs the plugin's defaults; the last step puts them back.
// blocklist_aliases and geolocation_provider stay unchanged so the shared VM
// gets no new aliases and no database download.
func TestAccFirewallmapSettingsResource(t *testing.T) {
	firewallmapPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_firewallmap_settings" "test" {}`,
				ResourceName:       "opnsense_firewallmap_settings.test",
				ImportState:        true,
				ImportStateId:      "firewallmap_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccFirewallmapSettingsConfig(true, "45.4642", "9.19", "ipv4", false, `["FWMAP_Feodo", "FWMAP_Spamhaus_DROP"]`, `["bogons"]`,
					"own", false, true, 7, 5, 120, 128, 300),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewallmap_settings.test", "discover_external_ip", "true"),
					resource.TestCheckResourceAttr("opnsense_firewallmap_settings.test", "latitude", "45.4642"),
					resource.TestCheckResourceAttr("opnsense_firewallmap_settings.test", "longitude", "9.19"),
					resource.TestCheckResourceAttr("opnsense_firewallmap_settings.test", "ipv6_home", "ipv4"),
					resource.TestCheckResourceAttr("opnsense_firewallmap_settings.test", "crowdsec", "false"),
					resource.TestCheckResourceAttr("opnsense_firewallmap_settings.test", "threat_lists.#", "2"),
					resource.TestCheckTypeSetElemAttr("opnsense_firewallmap_settings.test", "threat_lists.*", "FWMAP_Feodo"),
					resource.TestCheckTypeSetElemAttr("opnsense_firewallmap_settings.test", "threat_lists.*", "FWMAP_Spamhaus_DROP"),
					resource.TestCheckTypeSetElemAttr("opnsense_firewallmap_settings.test", "operational_sets.*", "bogons"),
					resource.TestCheckResourceAttr("opnsense_firewallmap_settings.test", "carp_backup_view", "own"),
					resource.TestCheckResourceAttr("opnsense_firewallmap_settings.test", "record_threats", "false"),
					resource.TestCheckResourceAttr("opnsense_firewallmap_settings.test", "audit_log", "true"),
					resource.TestCheckResourceAttr("opnsense_firewallmap_settings.test", "update_days", "7"),
					resource.TestCheckResourceAttr("opnsense_firewallmap_settings.test", "interval_min", "5"),
					resource.TestCheckResourceAttr("opnsense_firewallmap_settings.test", "interval_max", "120"),
					resource.TestCheckResourceAttr("opnsense_firewallmap_settings.test", "helper_memory", "128"),
					resource.TestCheckResourceAttr("opnsense_firewallmap_settings.test", "max_flows", "300"),
					// Unset attributes keep the firewall's value.
					resource.TestCheckResourceAttr("opnsense_firewallmap_settings.test", "geolocation_provider", "auto"),
					resource.TestCheckResourceAttr("opnsense_firewallmap_settings.test", "blocklist_aliases", "false"),
					testAccFirewallmapSettingsDataSourcePair(),
				),
			},
			{
				Config: testAccFirewallmapSettingsConfig(false, "", "", "auto", true, `[]`, `[]`, "mirror", true, false, 3, 2, 60, -1, 150),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewallmap_settings.test", "latitude", ""),
					resource.TestCheckResourceAttr("opnsense_firewallmap_settings.test", "threat_lists.#", "0"),
					resource.TestCheckResourceAttr("opnsense_firewallmap_settings.test", "operational_sets.#", "0"),
					resource.TestCheckResourceAttr("opnsense_firewallmap_settings.test", "record_threats", "true"),
					resource.TestCheckResourceAttr("opnsense_firewallmap_settings.test", "helper_memory", "-1"),
					testAccFirewallmapSettingsDataSourcePair(),
				),
			},
		},
	})
}

func TestAccFirewallmapSettingsResource_CreateBlocked(t *testing.T) {
	firewallmapPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_firewallmap_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}

func testAccFirewallmapSettingsDataSourcePair() resource.TestCheckFunc {
	var checks []resource.TestCheckFunc
	for _, a := range strings.Fields(firewallmapAttrs) {
		checks = append(checks, resource.TestCheckResourceAttrPair("data.opnsense_firewallmap_settings.test", a, "opnsense_firewallmap_settings.test", a))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}

func testAccFirewallmapSettingsConfig(discover bool, lat, lon, ipv6Home string, crowdsec bool, threatLists, operationalSets, carp string,
	recordThreats, auditLog bool, updateDays, intervalMin, intervalMax, helperMemory, maxFlows int) string {
	return fmt.Sprintf(`
resource "opnsense_firewallmap_settings" "test" {
  discover_external_ip = %t
  latitude             = %q
  longitude            = %q
  ipv6_home            = %q
  crowdsec             = %t
  threat_lists         = %s
  operational_sets     = %s
  carp_backup_view     = %q
  record_threats       = %t
  audit_log            = %t
  update_days          = %d
  interval_min         = %d
  interval_max         = %d
  helper_memory        = %d
  max_flows            = %d
}

data "opnsense_firewallmap_settings" "test" {
  depends_on = [opnsense_firewallmap_settings.test]
}
`, discover, lat, lon, ipv6Home, crowdsec, threatLists, operationalSets, carp, recordThreats, auditLog, updateDays, intervalMin, intervalMax, helperMemory, maxFlows)
}
