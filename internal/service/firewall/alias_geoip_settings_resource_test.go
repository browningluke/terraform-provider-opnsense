package firewall_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The test VM has no GeoIP URL (OPNsense's default); the last step puts that back.
// Based on the test in browningluke/terraform-provider-opnsense#176 by @brennanneoh.
func TestAccFirewallAliasGeoIPSettingsResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_firewall_alias_geoip_settings" "test" {}`,
				ResourceName:       "opnsense_firewall_alias_geoip_settings.test",
				ImportState:        true,
				ImportStateId:      "firewall_alias_geoip_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccFirewallAliasGeoIPSettingsConfig("https://geoip.example.com/GeoLite2-Country-CSV.zip?license_key=tf-acc"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_alias_geoip_settings.test", "url", "https://geoip.example.com/GeoLite2-Country-CSV.zip?license_key=tf-acc"),
					resource.TestCheckResourceAttrPair("data.opnsense_firewall_alias_geoip_settings.test", "url", "opnsense_firewall_alias_geoip_settings.test", "url"),
					resource.TestCheckResourceAttrPair("data.opnsense_firewall_alias_geoip_settings.test", "id", "opnsense_firewall_alias_geoip_settings.test", "id"),
				),
			},
			{
				Config: testAccFirewallAliasGeoIPSettingsConfig(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_alias_geoip_settings.test", "url", ""),
					resource.TestCheckResourceAttr("data.opnsense_firewall_alias_geoip_settings.test", "url", ""),
				),
			},
		},
	})
}

func TestAccFirewallAliasGeoIPSettingsResource_CreateBlocked(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_firewall_alias_geoip_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}

func testAccFirewallAliasGeoIPSettingsConfig(url string) string {
	return fmt.Sprintf(`
resource "opnsense_firewall_alias_geoip_settings" "test" {
  url = %q
}

data "opnsense_firewall_alias_geoip_settings" "test" {
  depends_on = [opnsense_firewall_alias_geoip_settings.test]
}
`, url)
}
