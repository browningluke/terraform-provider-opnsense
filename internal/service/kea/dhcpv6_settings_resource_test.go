package kea_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

var dhcpv6SettingsAttrs = []string{"id", "enabled", "manual_config", "interfaces.#", "service_sockets_max_retries", "service_sockets_retry_wait_time",
	"valid_lifetime", "decline_probation_period", "firewall_rules", "mac_sources.#"}

// The server stays disabled, so the VM never starts kea-dhcp6. The last apply
// step puts back the values scripts/opnsense-setup.jsonc (CI) and the test VM use.
func TestAccKeaDhcpv6SettingsResource(t *testing.T) {
	const res = "opnsense_kea_dhcpv6_settings.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_kea_dhcpv6_settings" "test" {}`,
				ResourceName:       res,
				ImportState:        true,
				ImportStateId:      "kea_dhcpv6_settings",
				ImportStatePersist: true,
			},
			{
				Config: `
resource "opnsense_kea_dhcpv6_settings" "test" {
  enabled                         = false
  interfaces                      = ["wan"]
  service_sockets_max_retries     = 5
  service_sockets_retry_wait_time = 2000
  valid_lifetime                  = 3600
  decline_probation_period        = 600
  mac_sources                     = ["duid", "ipv6-link-local"]
}

data "opnsense_kea_dhcpv6_settings" "test" {
  depends_on = [opnsense_kea_dhcpv6_settings.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "id", "kea_dhcpv6_settings"),
					resource.TestCheckResourceAttr(res, "service_sockets_max_retries", "5"),
					resource.TestCheckResourceAttr(res, "service_sockets_retry_wait_time", "2000"),
					resource.TestCheckResourceAttr(res, "valid_lifetime", "3600"),
					resource.TestCheckResourceAttr(res, "decline_probation_period", "600"),
					resource.TestCheckResourceAttr(res, "mac_sources.#", "2"),
					checkDataSourcePairs("opnsense_kea_dhcpv6_settings", dhcpv6SettingsAttrs...),
				),
			},
			{
				Config: `
resource "opnsense_kea_dhcpv6_settings" "test" {
  enabled                         = false
  interfaces                      = ["wan"]
  service_sockets_max_retries     = -1
  service_sockets_retry_wait_time = -1
  valid_lifetime                  = 4000
  decline_probation_period        = -1
  firewall_rules                  = true
  mac_sources                     = ["ipv6-link-local"]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "service_sockets_max_retries", "-1"),
					resource.TestCheckResourceAttr(res, "decline_probation_period", "-1"),
					resource.TestCheckResourceAttr(res, "valid_lifetime", "4000"),
					resource.TestCheckResourceAttr(res, "mac_sources.#", "1"),
				),
			},
			// Unset attributes are unmanaged: dropping them plans nothing.
			{
				Config: `resource "opnsense_kea_dhcpv6_settings" "test" {}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

func TestAccKeaDhcpv6SettingsResource_CreateBlocked(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:      `resource "opnsense_kea_dhcpv6_settings" "test" {}`,
			ExpectError: regexp.MustCompile(`Import\s+Required`),
		}},
	})
}
