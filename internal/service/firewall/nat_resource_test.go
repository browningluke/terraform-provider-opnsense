package firewall_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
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
