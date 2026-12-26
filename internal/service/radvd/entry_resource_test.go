package radvd_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const entryRes = "opnsense_radvd_entry.test"

var entryAttrs = []string{
	"id", "enabled", "interface", "constructor", "mode", "min_interval", "max_interval", "priority",
	"deprecate_prefix", "remove_adv_on_exit", "default_lifetime", "preferred_lifetime", "valid_lifetime",
	"source_address", "nat64_prefix", "nat64_prefix_lifetime", "link_mtu", "hop_limit", "dns",
	"rdnss.#", "rdnss_lifetime", "dnssl.#", "dnssl_lifetime", "routes.#", "route_lifetime", "remove_route",
}

func pairEntryDataSource() resource.TestCheckFunc {
	var checks []resource.TestCheckFunc
	for _, a := range entryAttrs {
		checks = append(checks, resource.TestCheckResourceAttrPair("data.opnsense_radvd_entry.test", a, entryRes, a))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}

// The test VM's wan is often on a real network, so the entry stays disabled:
// radvd never sends router advertisements during the test. The first step sets
// no optional attribute, so every default must match what OPNsense stores.
func TestAccRadvdEntryResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccRadvdEntryConfig(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(entryRes, "id"),
					resource.TestCheckResourceAttr(entryRes, "interface", "wan"),
					resource.TestCheckResourceAttr(entryRes, "enabled", "false"),
					resource.TestCheckResourceAttr(entryRes, "mode", "stateless"),
					resource.TestCheckResourceAttr(entryRes, "priority", "medium"),
					resource.TestCheckResourceAttr(entryRes, "min_interval", "200"),
					resource.TestCheckResourceAttr(entryRes, "max_interval", "600"),
					resource.TestCheckResourceAttr(entryRes, "hop_limit", "64"),
					resource.TestCheckResourceAttr(entryRes, "dns", "true"),
					resource.TestCheckResourceAttr(entryRes, "rdnss.#", "0"),
					resource.TestCheckResourceAttr(entryRes, "link_mtu", "-1"),
					resource.TestCheckResourceAttr(entryRes, "nat64_prefix_lifetime", "-1"),
					resource.TestCheckResourceAttr(entryRes, "deprecate_prefix", ""),
					pairEntryDataSource(),
				),
			},
			{
				ResourceName:      entryRes,
				ImportState:       true,
				ImportStateVerify: true,
			},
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
					resource.TestCheckResourceAttr(entryRes, "mode", "assist"),
					resource.TestCheckResourceAttr(entryRes, "priority", "high"),
					resource.TestCheckResourceAttr(entryRes, "max_interval", "60"),
					resource.TestCheckResourceAttr(entryRes, "default_lifetime", "1800"),
					resource.TestCheckResourceAttr(entryRes, "remove_adv_on_exit", "on"),
					resource.TestCheckResourceAttr(entryRes, "rdnss.#", "2"),
					resource.TestCheckTypeSetElemAttr(entryRes, "rdnss.*", "2001:db8::53"),
					resource.TestCheckTypeSetElemAttr(entryRes, "routes.*", "2001:db8:1::/64"),
					resource.TestCheckResourceAttr(entryRes, "nat64_prefix", "64:ff9b::/96"),
					pairEntryDataSource(),
				),
			},
			{
				ResourceName:      entryRes,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Back to the defaults
			{
				Config: testAccRadvdEntryConfig(`dns = false`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(entryRes, "mode", "stateless"),
					resource.TestCheckResourceAttr(entryRes, "dns", "false"),
					resource.TestCheckResourceAttr(entryRes, "rdnss.#", "0"),
					resource.TestCheckResourceAttr(entryRes, "link_mtu", "-1"),
					resource.TestCheckResourceAttr(entryRes, "nat64_prefix", ""),
				),
			},
		},
	})
}

// AdvCurHopLimit exists from OPNsense 26.1.7.
func TestAccRadvdEntryResource_hopLimit(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.MinVersionPreCheck(t, "26.1.7") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccRadvdEntryConfig(`hop_limit = 32`),
				Check:  resource.TestCheckResourceAttr(entryRes, "hop_limit", "32"),
			},
			{
				ResourceName:      entryRes,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// nat64prefixLifetime exists from OPNsense 26.7.9.
func TestAccRadvdEntryResource_nat64PrefixLifetime(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.MinVersionPreCheck(t, "26.7.9") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccRadvdEntryConfig(`
  nat64_prefix          = "64:ff9b::/96"
  nat64_prefix_lifetime = 3600`),
				Check: resource.TestCheckResourceAttr(entryRes, "nat64_prefix_lifetime", "3600"),
			},
			{
				ResourceName:      entryRes,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccRadvdEntryDataSource_NotFound(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
data "opnsense_radvd_entry" "test" {
  id = "00000000-0000-0000-0000-000000000000"
}
`,
				ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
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
  id = opnsense_radvd_entry.test.id
}
`, extra)
}
