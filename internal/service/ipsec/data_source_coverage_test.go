package ipsec_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// dsCovPairs pairs id, attrs and every attribute in the data source's state
// (which covers set elements) with the resource.
func dsCovPairs(typ string, attrs ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		d := "data." + typ + ".test"
		ds, ok := s.RootModule().Resources[d]
		if !ok {
			return fmt.Errorf("%s not found in state", d)
		}
		keys := append([]string{"id"}, attrs...)
		for k := range ds.Primary.Attributes {
			if k != "%" {
				keys = append(keys, k)
			}
		}
		var checks []resource.TestCheckFunc
		for _, k := range keys {
			checks = append(checks, resource.TestCheckResourceAttrPair(d, k, typ+".test", k))
		}
		return resource.ComposeAggregateTestCheckFunc(checks...)(s)
	}
}

// The test VM has automatic VPN rules on and no passthrough networks; the
// last step puts that back.
func TestAccIpsecSettingsDataSource(t *testing.T) {
	config := func(body string) string {
		return `
resource "opnsense_ipsec_settings" "test" {
  ` + body + `
}

data "opnsense_ipsec_settings" "test" {
  depends_on = [opnsense_ipsec_settings.test]
}
`
	}
	pairs := dsCovPairs("opnsense_ipsec_settings", "disable_vpn_rules", "enabled", "local_group", "passthrough_networks.#", "prefer_old_sa", "user_sources.#")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_ipsec_settings" "test" {}`,
				ResourceName:       "opnsense_ipsec_settings.test",
				ImportState:        true,
				ImportStateId:      "ipsec_settings",
				ImportStatePersist: true,
			},
			{Config: config(`disable_vpn_rules    = true
  passthrough_networks = ["192.0.2.0/24", "198.51.100.0/24"]`), Check: pairs},
			{Config: config(`disable_vpn_rules    = false
  passthrough_networks = []`), Check: pairs},
		},
	})
}
