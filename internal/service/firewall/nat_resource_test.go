package firewall_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// The CI VM only has wan; the target is left empty (interface address). The
// fourth step leaves the newer attributes out of the config: they keep their
// values in OPNsense, so the plan is empty (a provider upgrade must not reset them).
func TestAccFirewallNATResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccFirewallNATConfig(false, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("opnsense_firewall_nat.test", "id"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "interface", "wan"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "static_port", "false"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "pool_options", ""),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "categories.#", "0"),
				),
			},
			{
				ResourceName:      "opnsense_firewall_nat.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccFirewallNATConfig(true, "tf_nat"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "static_port", "true"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "endpoint_independent", "true"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "no_sync", "true"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "set_local_tag", "tf_nat"),
				),
			},
			{
				Config: testAccFirewallNATBaseConfig(),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "endpoint_independent", "true"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "no_sync", "true"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "set_local_tag", "tf_nat"),
				),
			},
			{
				Config: testAccFirewallNATConfig(false, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "endpoint_independent", "false"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "no_sync", "false"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "set_local_tag", ""),
				),
			},
		},
	})
}

func testAccFirewallNATConfig(flags bool, tag string) string {
	return fmt.Sprintf(`
resource "opnsense_firewall_nat" "test" {
  interface = "wan"
  protocol  = "UDP" # endpoint_independent is UDP only (26.7.11+)

  source = {
    net = "10.99.0.0/24"
  }

  target = {
    ip = ""
  }

  static_port          = %[1]t
  endpoint_independent = %[1]t
  no_sync              = %[1]t
  set_local_tag        = %[2]q
  description          = "tf acceptance test source NAT"
}
`, flags, tag)
}

// testAccFirewallNATBaseConfig sets only the attributes that existed before
// no_sync, categories, pool options, tags and endpoint_independent.
func testAccFirewallNATBaseConfig() string {
	return `
resource "opnsense_firewall_nat" "test" {
  interface = "wan"
  protocol  = "UDP"

  source = {
    net = "10.99.0.0/24"
  }

  target = {
    ip = ""
  }

  static_port = true
  description = "tf acceptance test source NAT"
}
`
}
