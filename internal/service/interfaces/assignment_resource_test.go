package interfaces_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Requires OPNsense >= 26.7.7. The CI VM has a single NIC (vtnet0), so a VLAN is assigned.
const testAccAssignmentVlan = `
resource "opnsense_interfaces_vlan" "assign" {
  description = "tfacc assignment"
  tag         = 3902
  priority    = 0
  parent      = "vtnet0"
  device      = "vlan0.3902"
}
`

var assignmentAttrs = []string{
	"id", "device", "description", "enabled", "lock", "block_private", "block_bogons", "spoof_mac",
	"promiscuous", "mtu", "mss", "gateway_interface", "ipv4_type", "ipv4_address", "ipv4_gateway",
	"ipv6_type", "ipv6_address", "ipv6_gateway", "dhcp_hostname", "track6_interface", "track6_prefix_id",
}

func TestAccInterfacesAssignmentResource(t *testing.T) {
	checks := []resource.TestCheckFunc{
		resource.TestMatchResourceAttr("opnsense_interfaces_assignment.test", "id", regexpOpt),
		resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "enabled", "true"),
		resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "mtu", "1400"),
		resource.TestCheckResourceAttr("data.opnsense_interfaces_assignment.test", "ipv4_address", "192.0.2.1/24"),
		resource.TestCheckResourceAttrSet("data.opnsense_interfaces_assignment.wan", "device"),
	}
	for _, a := range assignmentAttrs {
		checks = append(checks, resource.TestCheckResourceAttrPair("data.opnsense_interfaces_assignment.test", a, "opnsense_interfaces_assignment.test", a))
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.MinVersionPreCheck(t, "26.7.7") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccAssignmentVlan + `
resource "opnsense_interfaces_assignment" "test" {
  device       = opnsense_interfaces_vlan.assign.device
  description  = "TFACC"
  ipv4_type    = "staticv4"
  ipv4_address = "192.0.2.1/24"
  mtu          = 1400
}

data "opnsense_interfaces_assignment" "test" {
  id = opnsense_interfaces_assignment.test.id
}

data "opnsense_interfaces_assignment" "wan" {
  id = "wan"
}`,
				Check: resource.ComposeAggregateTestCheckFunc(checks...),
			},
			{
				ResourceName:      "opnsense_interfaces_assignment.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAssignmentVlan + `
resource "opnsense_interfaces_assignment" "test" {
  device       = opnsense_interfaces_vlan.assign.device
  description  = "TFACC2"
  ipv4_type    = "staticv4"
  ipv4_address = "192.0.2.1/25"
  lock         = true
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "description", "TFACC2"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "lock", "true"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "mtu", "-1"),
				),
			},
		},
	})
}

func TestAccInterfacesAssignmentDataSource_NotFound(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.MinVersionPreCheck(t, "26.7.7") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `data "opnsense_interfaces_assignment" "test" { id = "opt999" }`,
				ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
			},
		},
	})
}

var regexpOpt = regexp.MustCompile(`^opt[0-9]+$`)
