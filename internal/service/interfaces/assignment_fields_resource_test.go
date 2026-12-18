package interfaces_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// TestAccInterfacesAssignmentResource_dhcpFields covers the DHCP, DHCPv6 and
// hardware attributes. Requires OPNsense >= 26.7.7, like the base test. The
// third step drops them from the config: unset attributes keep the values in
// OPNsense, so the plan is empty (a provider upgrade must not reset them).
func TestAccInterfacesAssignmentResource_dhcpFields(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.MinVersionPreCheck(t, "26.7.7") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccAssignmentVlan + `
resource "opnsense_interfaces_assignment" "test" {
  device             = opnsense_interfaces_vlan.assign.device
  description        = "TFACC_FIELDS"
  ipv4_type          = "dhcp"
  dhcp_alias_address = "192.0.2.10"
  dhcp_alias_subnet  = 24
  dhcp_honour_mtu    = true
  dhcp_vlan_priority = 3
  dhcp_reject_from   = ["192.0.2.254"]

  ipv6_type             = "dhcp6"
  dhcp6_ia_pd_len       = "8"
  dhcp6_ia_pd_send_hint = true
  dhcp6_prefix_only     = true
  dhcp6_vlan_priority   = 3
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "dhcp_alias_subnet", "24"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "dhcp_vlan_priority", "3"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "dhcp_reject_from.#", "1"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "dhcp6_ia_pd_len", "8"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "dhcp6_prefix_only", "true"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "disable_vlan_hw_filter", "0"),
				),
			},
			{
				ResourceName:      "opnsense_interfaces_assignment.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAssignmentVlan + `
resource "opnsense_interfaces_assignment" "test" {
  device      = opnsense_interfaces_vlan.assign.device
  description = "TFACC_FIELDS"
  ipv4_type   = "dhcp"
  ipv6_type   = "dhcp6"
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "dhcp6_ia_pd_len", "8"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "dhcp6_prefix_only", "true"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "dhcp_alias_subnet", "24"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "dhcp_reject_from.#", "1"),
				),
			},
			{
				Config: testAccAssignmentVlan + `
resource "opnsense_interfaces_assignment" "test" {
  device                 = opnsense_interfaces_vlan.assign.device
  description            = "TFACC_FIELDS"
  ipv4_type              = "dhcp"
  ipv6_type              = "dhcp6"
  dhcp6_ia_pd_len        = "4"
  hw_settings_overwrite  = true
  disable_vlan_hw_filter = "1"
  dhcp6_prefix_only      = false
  dhcp_alias_address     = ""
  dhcp_alias_subnet      = -1
  dhcp_reject_from       = []
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "dhcp6_ia_pd_len", "4"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "dhcp6_prefix_only", "false"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "dhcp_alias_subnet", "-1"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "disable_vlan_hw_filter", "1"),
				),
			},
		},
	})
}
