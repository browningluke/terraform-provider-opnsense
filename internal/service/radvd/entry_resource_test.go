package radvd_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The test VM's wan is often on a real network, so the entry stays disabled:
// radvd never sends router advertisements during the test. hop_limit and
// nat64_prefix_lifetime need OPNsense 26.7 and are covered by
// TestAccRadvdEntryResource_since267.
func TestAccRadvdEntryResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccRadvdEntryConfig(`mode = "unmanaged"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("opnsense_radvd_entry.test", "id"),
					resource.TestCheckResourceAttr("opnsense_radvd_entry.test", "interface", "wan"),
					resource.TestCheckResourceAttr("opnsense_radvd_entry.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_radvd_entry.test", "mode", "unmanaged"),
					resource.TestCheckResourceAttr("opnsense_radvd_entry.test", "priority", "medium"),
					resource.TestCheckResourceAttr("opnsense_radvd_entry.test", "min_interval", "200"),
					resource.TestCheckResourceAttr("opnsense_radvd_entry.test", "max_interval", "600"),
					resource.TestCheckResourceAttr("opnsense_radvd_entry.test", "hop_limit", "64"),
					resource.TestCheckResourceAttr("opnsense_radvd_entry.test", "dns", "true"),
					resource.TestCheckResourceAttr("opnsense_radvd_entry.test", "rdnss.#", "0"),
					resource.TestCheckResourceAttr("opnsense_radvd_entry.test", "link_mtu", "-1"),
					resource.TestCheckResourceAttr("opnsense_radvd_entry.test", "deprecate_prefix", ""),
					resource.TestCheckResourceAttrPair("data.opnsense_radvd_entry.test", "id", "opnsense_radvd_entry.test", "id"),
					resource.TestCheckResourceAttr("data.opnsense_radvd_entry.test", "mode", "unmanaged"),
				),
			},
			// ImportState testing, by UUID and by interface
			{
				ResourceName:      "opnsense_radvd_entry.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      "opnsense_radvd_entry.test",
				ImportState:       true,
				ImportStateId:     "wan",
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: testAccRadvdEntryConfig(`
  mode                  = "assist"
  priority              = "high"
  min_interval          = 30
  max_interval          = 60
  default_lifetime      = 1800
  preferred_lifetime    = 3600
  valid_lifetime        = 7200
  deprecate_prefix      = "off"
  remove_adv_on_exit    = "on"
  link_mtu              = 1400
  rdnss                 = ["2001:db8::53", "2001:db8::54"]
  rdnss_lifetime        = 600
  dnssl                 = ["example.com"]
  dnssl_lifetime        = 600
  routes                = ["2001:db8:1::/64"]
  route_lifetime        = 1800
  remove_route          = "off"
  nat64_prefix          = "64:ff9b::/96"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_radvd_entry.test", "mode", "assist"),
					resource.TestCheckResourceAttr("opnsense_radvd_entry.test", "priority", "high"),
					resource.TestCheckResourceAttr("opnsense_radvd_entry.test", "max_interval", "60"),
					resource.TestCheckResourceAttr("opnsense_radvd_entry.test", "rdnss.#", "2"),
					resource.TestCheckTypeSetElemAttr("opnsense_radvd_entry.test", "rdnss.*", "2001:db8::53"),
					resource.TestCheckTypeSetElemAttr("opnsense_radvd_entry.test", "routes.*", "2001:db8:1::/64"),
					resource.TestCheckResourceAttr("opnsense_radvd_entry.test", "nat64_prefix", "64:ff9b::/96"),
					resource.TestCheckResourceAttr("data.opnsense_radvd_entry.test", "rdnss.#", "2"),
				),
			},
			// Back to the defaults
			{
				Config: testAccRadvdEntryConfig(`dns = false`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_radvd_entry.test", "mode", "stateless"),
					resource.TestCheckResourceAttr("opnsense_radvd_entry.test", "dns", "false"),
					resource.TestCheckResourceAttr("opnsense_radvd_entry.test", "rdnss.#", "0"),
					resource.TestCheckResourceAttr("opnsense_radvd_entry.test", "link_mtu", "-1"),
					resource.TestCheckResourceAttr("opnsense_radvd_entry.test", "nat64_prefix", ""),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

// TestAccRadvdEntryResource_since267 covers the attributes OPNsense 26.7 added.
func TestAccRadvdEntryResource_since267(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.MinVersionPreCheck(t, "26.7") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccRadvdEntryConfig(`
  hop_limit             = 32
  nat64_prefix          = "64:ff9b::/96"
  nat64_prefix_lifetime = 3600`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_radvd_entry.test", "hop_limit", "32"),
					resource.TestCheckResourceAttr("opnsense_radvd_entry.test", "nat64_prefix_lifetime", "3600"),
				),
			},
			{
				ResourceName:      "opnsense_radvd_entry.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccRadvdEntryConfig(extra string) string {
	return fmt.Sprintf(`
resource "opnsense_radvd_entry" "test" {
  interface = "wan"
  enabled   = false
  %s
}

data "opnsense_radvd_entry" "test" {
  interface = opnsense_radvd_entry.test.interface
  depends_on = [opnsense_radvd_entry.test]
}
`, extra)
}
