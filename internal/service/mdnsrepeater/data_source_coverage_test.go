package mdnsrepeater_test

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

// The test VM keeps the repeater disabled on wan with no blocklist; the last
// step puts that back.
func TestAccMdnsrepeaterSettingsDataSource_Pair(t *testing.T) {
	config := func(body string) string {
		return `
resource "opnsense_mdnsrepeater_settings" "test" {
  ` + body + `
}

data "opnsense_mdnsrepeater_settings" "test" {
  depends_on = [opnsense_mdnsrepeater_settings.test]
}
`
	}
	pairs := dsCovPairs("opnsense_mdnsrepeater_settings", "blocklist.#", "enable_carp", "enabled", "interfaces.#")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PluginPreCheck(t, plugin, endpoint) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_mdnsrepeater_settings" "test" {}`,
				ResourceName:       "opnsense_mdnsrepeater_settings.test",
				ImportState:        true,
				ImportStateId:      "mdnsrepeater_settings",
				ImportStatePersist: true,
			},
			{Config: config(`enabled     = false
  enable_carp = true
  interfaces  = ["wan"]
  blocklist   = ["192.0.2.0/24", "198.51.100.10/32"]`), Check: pairs},
			{Config: config(`enabled     = false
  enable_carp = false
  interfaces  = ["wan"]
  blocklist   = []`), Check: pairs},
		},
	})
}
