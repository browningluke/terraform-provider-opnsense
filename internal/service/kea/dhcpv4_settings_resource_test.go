package kea_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

var dhcpv4SettingsAttrs = []string{"id", "enabled", "manual_config", "interfaces.#", "service_sockets_max_retries", "service_sockets_retry_wait_time",
	"valid_lifetime", "decline_probation_period", "firewall_rules", "dhcp_socket_type", "compatibility.#"}

// The server stays disabled, so the VM never starts kea-dhcp4. The last apply
// step puts back the values scripts/opnsense-setup.jsonc (CI) and the test VM use.
func TestAccKeaDhcpv4SettingsResource(t *testing.T) {
	const res = "opnsense_kea_dhcpv4_settings.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_kea_dhcpv4_settings" "test" {}`,
				ResourceName:       res,
				ImportState:        true,
				ImportStateId:      "kea_dhcpv4_settings",
				ImportStatePersist: true,
			},
			{
				Config: `
resource "opnsense_kea_dhcpv4_settings" "test" {
  enabled                         = false
  interfaces                      = ["wan"]
  service_sockets_max_retries     = 5
  service_sockets_retry_wait_time = 2000
  valid_lifetime                  = 3600
  decline_probation_period        = 600
  dhcp_socket_type                = "udp"
  compatibility                   = ["lenient-option-parsing", "ignore-rai-link-selection"]
}

data "opnsense_kea_dhcpv4_settings" "test" {
  depends_on = [opnsense_kea_dhcpv4_settings.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "id", "kea_dhcpv4_settings"),
					resource.TestCheckResourceAttr(res, "service_sockets_max_retries", "5"),
					resource.TestCheckResourceAttr(res, "service_sockets_retry_wait_time", "2000"),
					resource.TestCheckResourceAttr(res, "valid_lifetime", "3600"),
					resource.TestCheckResourceAttr(res, "decline_probation_period", "600"),
					resource.TestCheckResourceAttr(res, "dhcp_socket_type", "udp"),
					resource.TestCheckResourceAttr(res, "compatibility.#", "2"),
					checkDataSourcePairs("opnsense_kea_dhcpv4_settings", dhcpv4SettingsAttrs...),
				),
			},
			{
				Config: `
resource "opnsense_kea_dhcpv4_settings" "test" {
  enabled                         = false
  interfaces                      = ["wan"]
  service_sockets_max_retries     = -1
  service_sockets_retry_wait_time = -1
  valid_lifetime                  = 4000
  decline_probation_period        = -1
  firewall_rules                  = true
  dhcp_socket_type                = "raw"
  compatibility                   = []
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "service_sockets_max_retries", "-1"),
					resource.TestCheckResourceAttr(res, "decline_probation_period", "-1"),
					resource.TestCheckResourceAttr(res, "valid_lifetime", "4000"),
					resource.TestCheckResourceAttr(res, "compatibility.#", "0"),
				),
			},
			// Unset attributes are unmanaged: dropping them plans nothing.
			{
				Config: `resource "opnsense_kea_dhcpv4_settings" "test" {}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

func TestAccKeaDhcpv4SettingsResource_CreateBlocked(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:      `resource "opnsense_kea_dhcpv4_settings" "test" {}`,
			ExpectError: regexp.MustCompile(`Import\s+Required`),
		}},
	})
}
