package quagga_test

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

// The test VM has BGP disabled with no networks, router ID or best-path
// options; the last step puts those back.
func TestAccQuaggaBGPSettingsDataSource(t *testing.T) {
	quaggaPreCheck(t)

	config := func(body string) string {
		return `
resource "opnsense_quagga_bgp" "test" {
  ` + body + `
}

data "opnsense_quagga_bgp" "test" {
  depends_on = [opnsense_quagga_bgp.test]
}
`
	}
	pairs := dsCovPairs("opnsense_quagga_bgp", "as_number", "best_path.#", "distance", "enabled", "enforce_first_as", "graceful", "log_neighbor_changes", "maximum_paths", "maximum_paths_ibgp", "network_import_check", "networks.#", "router_id")
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_quagga_bgp" "test" {}`,
				ResourceName:       "opnsense_quagga_bgp.test",
				ImportState:        true,
				ImportStateId:      "quagga_bgp",
				ImportStatePersist: true,
			},
			{Config: config(`networks             = ["192.0.2.0/24", "198.51.100.0/24"]
  router_id            = "192.0.2.1"
  best_path            = ["compare-routerid"]
  log_neighbor_changes = true`), Check: pairs},
			{Config: config(`networks             = []
  router_id            = ""
  best_path            = []
  log_neighbor_changes = false`), Check: pairs},
		},
	})
}
