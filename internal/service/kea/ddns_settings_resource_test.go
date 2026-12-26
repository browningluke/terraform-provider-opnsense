package kea_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// DDNS stays disabled, so the VM never starts kea-dhcp-ddns. The last apply
// step puts back OPNsense's defaults, which the test VM and CI use.
func TestAccKeaDdnsSettingsResource(t *testing.T) {
	const res = "opnsense_kea_ddns_settings.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_kea_ddns_settings" "test" {}`,
				ResourceName:       res,
				ImportState:        true,
				ImportStateId:      "kea_ddns_settings",
				ImportStatePersist: true,
			},
			{
				Config: `
resource "opnsense_kea_ddns_settings" "test" {
  enabled     = false
  server_ip   = "127.0.0.2"
  server_port = 53002
}

data "opnsense_kea_ddns_settings" "test" {
  depends_on = [opnsense_kea_ddns_settings.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "id", "kea_ddns_settings"),
					resource.TestCheckResourceAttr(res, "server_ip", "127.0.0.2"),
					resource.TestCheckResourceAttr(res, "server_port", "53002"),
					checkDataSourcePairs("opnsense_kea_ddns_settings", "id", "enabled", "manual_config", "server_ip", "server_port"),
				),
			},
			{
				Config: `
resource "opnsense_kea_ddns_settings" "test" {
  enabled       = false
  manual_config = false
  server_ip     = "127.0.0.1"
  server_port   = 53001
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "server_ip", "127.0.0.1"),
					resource.TestCheckResourceAttr(res, "server_port", "53001"),
				),
			},
			{
				Config:           `resource "opnsense_kea_ddns_settings" "test" {}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
			},
		},
	})
}

func TestAccKeaDdnsSettingsResource_CreateBlocked(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:      `resource "opnsense_kea_ddns_settings" "test" {}`,
			ExpectError: regexp.MustCompile(`Import\s+Required`),
		}},
	})
}
