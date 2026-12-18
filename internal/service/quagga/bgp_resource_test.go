package quagga_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The test VM has BGP disabled with OPNsense's defaults (no networks, no
// router ID, no best-path options); the last step puts those back.
func TestAccQuaggaBGPSettingsResource(t *testing.T) {
	quaggaPreCheck(t)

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
			{
				Config: testAccQuaggaBGPSettingsConfig(`["192.0.2.0/24", "198.51.100.0/24"]`, "192.0.2.1", `["compare-routerid"]`, 200, true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_quagga_bgp.test", "networks.#", "2"),
					resource.TestCheckTypeSetElemAttr("opnsense_quagga_bgp.test", "networks.*", "198.51.100.0/24"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp.test", "router_id", "192.0.2.1"),
					resource.TestCheckTypeSetElemAttr("opnsense_quagga_bgp.test", "best_path.*", "compare-routerid"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp.test", "distance", "200"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp.test", "log_neighbor_changes", "true"),
					// Unset attributes keep the firewall's value.
					resource.TestCheckResourceAttr("opnsense_quagga_bgp.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp.test", "maximum_paths", "-1"),
					resource.TestCheckResourceAttr("data.opnsense_quagga_bgp.test", "networks.#", "2"),
					resource.TestCheckResourceAttr("data.opnsense_quagga_bgp.test", "router_id", "192.0.2.1"),
				),
			},
			{
				Config: testAccQuaggaBGPSettingsConfig(`[]`, "", `[]`, -1, false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_quagga_bgp.test", "networks.#", "0"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp.test", "router_id", ""),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp.test", "best_path.#", "0"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp.test", "distance", "-1"),
				),
			},
		},
	})
}

func TestAccQuaggaBGPSettingsResource_CreateBlocked(t *testing.T) {
	quaggaPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_quagga_bgp" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}

func testAccQuaggaBGPSettingsConfig(networks, routerID, bestPath string, distance int, logChanges bool) string {
	return fmt.Sprintf(`
resource "opnsense_quagga_bgp" "test" {
  networks             = %[1]s
  router_id            = %[2]q
  best_path            = %[3]s
  distance             = %[4]d
  log_neighbor_changes = %[5]t
}

data "opnsense_quagga_bgp" "test" {
  depends_on = [opnsense_quagga_bgp.test]
}
`, networks, routerID, bestPath, distance, logChanges)
}
