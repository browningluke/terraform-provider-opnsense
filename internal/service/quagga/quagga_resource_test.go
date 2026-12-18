package quagga_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// quaggaPreCheck skips without TF_ACC and without the os-frr plugin.
func quaggaPreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-frr", "/api/quagga/bgp/get")
}

// testAccQuaggaConfig builds a route map that references an AS path, prefix
// list and community list, and a neighbor that uses the prefix list and
// route map. The objects stay disabled so FRR never opens a session.
func testAccQuaggaConfig(desc string, localPref int, md5 string) string {
	return fmt.Sprintf(`
resource "opnsense_quagga_bgp_aspath" "test" {
  enabled     = false
  description = "tf-acc-%[1]s"
  number      = 64500
  action      = "permit"
  as          = "_64501$"
}

resource "opnsense_quagga_bgp_prefixlist" "test" {
  enabled     = false
  description = "tf-acc-%[1]s"
  name        = "tf-acc-prefixes"
  number      = 10
  action      = "permit"
  network     = "198.51.100.0/24"
}

resource "opnsense_quagga_bgp_communitylist" "test" {
  enabled     = false
  description = "tf-acc-%[1]s"
  number      = 100
  seq_number  = 10
  action      = "deny"
  community   = "64500:666"
}

resource "opnsense_quagga_bgp_routemap" "test" {
  enabled         = false
  description     = "tf-acc-%[1]s"
  name            = "tf-acc-routemap"
  action          = "permit"
  route_map_id    = 10
  aspaths         = [opnsense_quagga_bgp_aspath.test.id]
  prefix_lists    = [opnsense_quagga_bgp_prefixlist.test.id]
  community_lists = [opnsense_quagga_bgp_communitylist.test.id]
  set             = "local-preference %[2]d"
}

resource "opnsense_quagga_bgp_neighbor" "test" {
  enabled         = false
  description     = "tf-acc-%[1]s"
  peer_ip         = "192.0.2.1"
  remote_as       = 64501
  md5_password    = %[3]q
  local_ip        = "192.0.2.2" # OPNsense requires it with a password
  keep_alive      = 30
  hold_down       = 90
  prefix_list_in  = opnsense_quagga_bgp_prefixlist.test.id
  route_map_out   = opnsense_quagga_bgp_routemap.test.id
}

data "opnsense_quagga_bgp_aspath" "test" {
  id = opnsense_quagga_bgp_aspath.test.id
}

data "opnsense_quagga_bgp_prefixlist" "test" {
  id = opnsense_quagga_bgp_prefixlist.test.id
}

data "opnsense_quagga_bgp_communitylist" "test" {
  id = opnsense_quagga_bgp_communitylist.test.id
}

data "opnsense_quagga_bgp_routemap" "test" {
  id = opnsense_quagga_bgp_routemap.test.id
}

data "opnsense_quagga_bgp_neighbor" "test" {
  id = opnsense_quagga_bgp_neighbor.test.id
}
`, desc, localPref, md5)
}

func TestAccQuaggaBGPResources(t *testing.T) {
	quaggaPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccQuaggaConfig("first", 200, "tf-acc-secret"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_aspath.test", "as", "_64501$"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_prefixlist.test", "network", "198.51.100.0/24"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_prefixlist.test", "ip_version", "IPv4"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_communitylist.test", "community", "64500:666"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_routemap.test", "set", "local-preference 200"),
					resource.TestCheckResourceAttrPair("opnsense_quagga_bgp_routemap.test", "aspaths.0", "opnsense_quagga_bgp_aspath.test", "id"),
					resource.TestCheckResourceAttrPair("opnsense_quagga_bgp_neighbor.test", "prefix_list_in", "opnsense_quagga_bgp_prefixlist.test", "id"),
					resource.TestCheckResourceAttrPair("opnsense_quagga_bgp_neighbor.test", "route_map_out", "opnsense_quagga_bgp_routemap.test", "id"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_neighbor.test", "hold_down", "90"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_neighbor.test", "weight", "-1"),
					resource.TestCheckResourceAttrPair("data.opnsense_quagga_bgp_aspath.test", "as", "opnsense_quagga_bgp_aspath.test", "as"),
					resource.TestCheckResourceAttrPair("data.opnsense_quagga_bgp_prefixlist.test", "name", "opnsense_quagga_bgp_prefixlist.test", "name"),
					resource.TestCheckResourceAttrPair("data.opnsense_quagga_bgp_communitylist.test", "community", "opnsense_quagga_bgp_communitylist.test", "community"),
					resource.TestCheckResourceAttrPair("data.opnsense_quagga_bgp_routemap.test", "set", "opnsense_quagga_bgp_routemap.test", "set"),
					resource.TestCheckResourceAttrPair("data.opnsense_quagga_bgp_neighbor.test", "peer_ip", "opnsense_quagga_bgp_neighbor.test", "peer_ip"),
				),
			},
			{ResourceName: "opnsense_quagga_bgp_aspath.test", ImportState: true, ImportStateVerify: true},
			{ResourceName: "opnsense_quagga_bgp_prefixlist.test", ImportState: true, ImportStateVerify: true},
			{ResourceName: "opnsense_quagga_bgp_communitylist.test", ImportState: true, ImportStateVerify: true},
			{ResourceName: "opnsense_quagga_bgp_routemap.test", ImportState: true, ImportStateVerify: true},
			{ResourceName: "opnsense_quagga_bgp_neighbor.test", ImportState: true, ImportStateVerify: true},
			{
				Config: testAccQuaggaConfig("second", 300, "tf-acc-secret-2"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_aspath.test", "description", "tf-acc-second"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_routemap.test", "set", "local-preference 300"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_neighbor.test", "md5_password", "tf-acc-secret-2"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_neighbor.test", "description", "tf-acc-second"),
				),
			},
		},
	})
}

func TestAccQuaggaDataSources_NotFound(t *testing.T) {
	quaggaPreCheck(t)

	for _, typ := range []string{
		"opnsense_quagga_bgp_aspath", "opnsense_quagga_bgp_prefixlist", "opnsense_quagga_bgp_communitylist",
		"opnsense_quagga_bgp_routemap", "opnsense_quagga_bgp_neighbor", "opnsense_quagga_bgp_redistribution",
	} {
		t.Run(typ, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						Config:      `data "` + typ + `" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
						ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
					},
				},
			})
		})
	}
}
