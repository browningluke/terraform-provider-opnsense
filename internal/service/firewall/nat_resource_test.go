package firewall_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

const testAccFirewallNATAttrs = "enabled disable_nat sequence interface ip_protocol protocol source.net source.port source.invert " +
	"destination.net destination.port destination.invert target.ip target.port static_port log description"

// The test VM only has wan: the rules translate a documentation network to
// the wan address. Manual rules are not loaded while the source NAT mode is
// automatic, so the VM's traffic is untouched.
func TestAccFirewallNATResource(t *testing.T) {
	const r = "opnsense_firewall_nat.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Only the required attributes, so every default is exercised.
			{
				Config: `
resource "opnsense_firewall_nat" "test" {
  interface = "wan"
  protocol  = "any"
  target = {
    ip = "wanip"
  }
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(r, "id"),
					resource.TestCheckResourceAttr(r, "enabled", "true"),
					resource.TestCheckResourceAttr(r, "disable_nat", "false"),
					resource.TestCheckResourceAttr(r, "sequence", "1"),
					resource.TestCheckResourceAttr(r, "ip_protocol", "inet"),
					resource.TestCheckResourceAttr(r, "source.net", "any"),
					resource.TestCheckResourceAttr(r, "destination.net", "any"),
					resource.TestCheckResourceAttr(r, "target.ip", "wanip"),
					resource.TestCheckResourceAttr(r, "static_port", "false"),
					resource.TestCheckResourceAttr(r, "log", "false"),
					resource.TestCheckNoResourceAttr(r, "description"),
				),
			},
			{
				Config: testAccFirewallNATConfig("TCP", "192.0.2.0/24", "443", true, 5, "tf-acc source NAT"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "protocol", "TCP"),
					resource.TestCheckResourceAttr(r, "source.net", "192.0.2.0/24"),
					resource.TestCheckResourceAttr(r, "destination.port", "443"),
					resource.TestCheckResourceAttr(r, "static_port", "true"),
					resource.TestCheckResourceAttr(r, "log", "true"),
					resource.TestCheckResourceAttr(r, "sequence", "5"),
					resource.TestCheckResourceAttr(r, "description", "tf-acc source NAT"),
					testAccFirewallNATDataSourcePair(),
				),
			},
			{
				ResourceName:      r,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccFirewallNATConfig("UDP", "198.51.100.0/24", "", false, 7, "tf-acc source NAT updated"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "protocol", "UDP"),
					resource.TestCheckResourceAttr(r, "source.net", "198.51.100.0/24"),
					resource.TestCheckResourceAttr(r, "destination.port", ""),
					resource.TestCheckResourceAttr(r, "static_port", "false"),
					resource.TestCheckResourceAttr(r, "sequence", "7"),
					resource.TestCheckResourceAttr(r, "description", "tf-acc source NAT updated"),
					testAccFirewallNATDataSourcePair(),
				),
			},
		},
	})
}

func TestAccFirewallNATDataSource_NotFound(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `data "opnsense_firewall_nat" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
				ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
			},
		},
	})
}

func testAccFirewallNATDataSourcePair() resource.TestCheckFunc {
	var checks []resource.TestCheckFunc
	for _, a := range strings.Fields(testAccFirewallNATAttrs + " id") {
		checks = append(checks, resource.TestCheckResourceAttrPair("data.opnsense_firewall_nat.test", a, "opnsense_firewall_nat.test", a))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}

func testAccFirewallNATConfig(protocol, sourceNet, dstPort string, flags bool, sequence int, description string) string {
	return fmt.Sprintf(`
resource "opnsense_firewall_nat" "test" {
  interface   = "wan"
  protocol    = %[1]q
  sequence    = %[5]d
  log         = %[4]t
  static_port = %[4]t
  description = %[6]q

  source = {
    net = %[2]q
  }

  destination = {
    net  = "any"
    port = %[3]q
  }

  target = {
    ip = "wanip"
  }
}

data "opnsense_firewall_nat" "test" {
  id = opnsense_firewall_nat.test.id
}
`, protocol, sourceNet, dstPort, flags, sequence, description)
}

// The pool and endpoint-independent options need OPNsense 26.7.6. The step
// without them proves that a configuration written before these attributes
// existed keeps the values set in OPNsense (empty plan); the last step clears
// them explicitly. endpoint_independent is only valid for UDP rules.
func TestAccFirewallNATResource_RuleOptions(t *testing.T) {
	const r = "opnsense_firewall_nat.test"
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.AccPreCheck(t)
			acctest.MinVersionPreCheck(t, "26.7.6")
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccFirewallNATOptionsConfig(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "no_sync", "false"),
					resource.TestCheckResourceAttr(r, "categories.#", "0"),
					resource.TestCheckResourceAttr(r, "pool_options", ""),
					resource.TestCheckResourceAttr(r, "pool_options_source_hash_key", ""),
					resource.TestCheckResourceAttr(r, "endpoint_independent", "false"),
					resource.TestCheckResourceAttr(r, "set_local_tag", ""),
					resource.TestCheckResourceAttr(r, "match_local_tag", ""),
				),
			},
			{
				Config: testAccFirewallNATOptionsConfig(`
  no_sync                      = true
  categories                   = [opnsense_firewall_category.test.id]
  pool_options                 = "source-hash"
  pool_options_source_hash_key = "0x0123456789abcdef0123456789abcdef"
  endpoint_independent         = true
  set_local_tag                = "tf_nat"
  match_local_tag              = "tf_in"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "no_sync", "true"),
					resource.TestCheckResourceAttr(r, "categories.#", "1"),
					resource.TestCheckResourceAttrPair(r, "categories.0", "opnsense_firewall_category.test", "id"),
					resource.TestCheckResourceAttr(r, "pool_options", "source-hash"),
					resource.TestCheckResourceAttr(r, "pool_options_source_hash_key", "0x0123456789abcdef0123456789abcdef"),
					resource.TestCheckResourceAttr(r, "endpoint_independent", "true"),
					resource.TestCheckResourceAttr(r, "set_local_tag", "tf_nat"),
					resource.TestCheckResourceAttr(r, "match_local_tag", "tf_in"),
				),
			},
			{
				ResourceName:      r,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccFirewallNATOptionsConfig(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "no_sync", "true"),
					resource.TestCheckResourceAttr(r, "categories.#", "1"),
					resource.TestCheckResourceAttr(r, "pool_options", "source-hash"),
					resource.TestCheckResourceAttr(r, "set_local_tag", "tf_nat"),
				),
			},
			{
				Config: testAccFirewallNATOptionsConfig(`
  no_sync                      = false
  categories                   = []
  pool_options                 = ""
  pool_options_source_hash_key = ""
  endpoint_independent         = false
  set_local_tag                = ""
  match_local_tag              = ""
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "no_sync", "false"),
					resource.TestCheckResourceAttr(r, "categories.#", "0"),
					resource.TestCheckResourceAttr(r, "pool_options", ""),
					resource.TestCheckResourceAttr(r, "pool_options_source_hash_key", ""),
					resource.TestCheckResourceAttr(r, "endpoint_independent", "false"),
					resource.TestCheckResourceAttr(r, "set_local_tag", ""),
					resource.TestCheckResourceAttr(r, "match_local_tag", ""),
				),
			},
		},
	})
}

func testAccFirewallNATOptionsConfig(options string) string {
	return fmt.Sprintf(`
resource "opnsense_firewall_category" "test" {
  name = "tf-acc-source-nat"
}

resource "opnsense_firewall_nat" "test" {
  interface   = "wan"
  protocol    = "UDP"
  description = "tf-acc source NAT options"

  source = {
    net = "192.0.2.0/24"
  }

  target = {
    ip = "wanip"
  }
%s}
`, options)
}
