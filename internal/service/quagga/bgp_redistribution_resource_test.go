package quagga_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccQuaggaBGPRedistributionResource(t *testing.T) {
	quaggaPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccQuaggaBGPRedistributionConfig("static", "opnsense_quagga_bgp_routemap.test.id"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_redistribution.test", "redistribute", "static"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_redistribution.test", "enabled", "false"),
					resource.TestCheckResourceAttrPair("opnsense_quagga_bgp_redistribution.test", "route_map", "opnsense_quagga_bgp_routemap.test", "id"),
					resource.TestCheckResourceAttrPair("data.opnsense_quagga_bgp_redistribution.test", "route_map", "opnsense_quagga_bgp_routemap.test", "id"),
					resource.TestCheckResourceAttr("data.opnsense_quagga_bgp_redistribution.test", "redistribute", "static"),
				),
			},
			{ResourceName: "opnsense_quagga_bgp_redistribution.test", ImportState: true, ImportStateVerify: true},
			{
				Config: testAccQuaggaBGPRedistributionConfig("connected", `""`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_redistribution.test", "redistribute", "connected"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_redistribution.test", "route_map", ""),
				),
			},
		},
	})
}

func testAccQuaggaBGPRedistributionConfig(source, routeMap string) string {
	return fmt.Sprintf(`
resource "opnsense_quagga_bgp_routemap" "test" {
  enabled      = false
  description  = "tf-acc-redistribution"
  name         = "tf-acc-redistribution"
  action       = "permit"
  route_map_id = 20
}

resource "opnsense_quagga_bgp_redistribution" "test" {
  enabled      = false
  description  = "tf-acc-test"
  redistribute = %[1]q
  route_map    = %[2]s
}

data "opnsense_quagga_bgp_redistribution" "test" {
  id = opnsense_quagga_bgp_redistribution.test.id
}
`, source, routeMap)
}
