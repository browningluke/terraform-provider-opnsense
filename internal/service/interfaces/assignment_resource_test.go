package interfaces_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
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
	"media", "hw_settings_overwrite", "disable_checksum_offloading", "disable_segmentation_offloading",
	"disable_large_receive_offloading", "vlan_hw_filter", "dhcp_alias_address", "dhcp_alias_subnet", "dhcp_reject_from.#",
	"dhcp_honour_mtu", "dhcp_vlan_priority", "dhcp_send_options", "dhcp_request_options", "dhcp6_vlan_priority",
	"dhcp6_ia_pd_len", "dhcp6_prefix_only", "dhcp6_request_dns", "dhcp6_information_only", "dhcp6_ia_pd_send_hint",
	"dhcp6_rapid_commit", "dhcp6_prefix_id", "dhcp6_interface_id", "dhcp6_assoc_pd", "dhcp6_send_options",
	"dhcp6_request_options", "prefix_6rd", "gateway_6rd", "prefix_6rd_v4plen", "prefix_6rd_v4addr",
	"track6_interface_id", "track6_prefix_range", "track6_assoc_pd", "dhcpd6_track6_allow_override",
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

// TestAccInterfacesAssignmentResource_dhcpFields covers the hardware, DHCP and
// DHCPv6 attributes on a DHCP/DHCPv6 VLAN interface. The last step drops them
// from the configuration: they are unmanaged then, so nothing changes.
func TestAccInterfacesAssignmentResource_dhcpFields(t *testing.T) {
	const name = "opnsense_interfaces_assignment.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.MinVersionPreCheck(t, "26.7.7") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// A new interface gets OPNsense's defaults for every unset attribute.
				Config: testAccAssignmentVlan + testAccAssignmentDhcpConfig(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "vlan_hw_filter", "enabled"),
					resource.TestCheckResourceAttr(name, "dhcp6_ia_pd_len", "64"),
					resource.TestCheckResourceAttr(name, "dhcp6_request_dns", "false"),
					resource.TestCheckResourceAttr(name, "dhcp_honour_mtu", "false"),
					resource.TestCheckResourceAttr(name, "dhcp_vlan_priority", "-1"),
					resource.TestCheckResourceAttr(name, "dhcp_alias_address", ""),
					resource.TestCheckResourceAttr(name, "dhcp_reject_from.#", "0"),
				),
			},
			{
				Config: testAccAssignmentVlan + testAccAssignmentDhcpConfig(`
  hw_settings_overwrite       = true
  disable_checksum_offloading = true
  vlan_hw_filter              = "default"
  dhcp_alias_address          = "192.0.2.10"
  dhcp_alias_subnet           = 24
  dhcp_reject_from            = ["192.0.2.254", "192.0.2.253"]
  dhcp_honour_mtu             = true
  dhcp_vlan_priority          = 3
  dhcp6_vlan_priority         = 5
  dhcp6_ia_pd_len             = "56"
  dhcp6_request_dns           = true
  dhcp6_ia_pd_send_hint       = true
  dhcp6_prefix_id             = "0x1"
  dhcp6_assoc_pd              = 7
`) + `
data "opnsense_interfaces_assignment" "test" {
  id = opnsense_interfaces_assignment.test.id
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "hw_settings_overwrite", "true"),
					resource.TestCheckResourceAttr(name, "disable_checksum_offloading", "true"),
					resource.TestCheckResourceAttr(name, "vlan_hw_filter", "default"),
					resource.TestCheckResourceAttr(name, "dhcp_alias_address", "192.0.2.10"),
					resource.TestCheckResourceAttr(name, "dhcp_alias_subnet", "24"),
					resource.TestCheckResourceAttr(name, "dhcp_reject_from.#", "2"),
					resource.TestCheckTypeSetElemAttr(name, "dhcp_reject_from.*", "192.0.2.253"),
					resource.TestCheckResourceAttr(name, "dhcp_honour_mtu", "true"),
					resource.TestCheckResourceAttr(name, "dhcp_vlan_priority", "3"),
					resource.TestCheckResourceAttr(name, "dhcp6_vlan_priority", "5"),
					resource.TestCheckResourceAttr(name, "dhcp6_ia_pd_len", "56"),
					resource.TestCheckResourceAttr(name, "dhcp6_request_dns", "true"),
					resource.TestCheckResourceAttr(name, "dhcp6_ia_pd_send_hint", "true"),
					resource.TestCheckResourceAttr(name, "dhcp6_prefix_id", "0x1"),
					resource.TestCheckResourceAttr(name, "dhcp6_assoc_pd", "7"),
					resource.TestCheckResourceAttrPair("data.opnsense_interfaces_assignment.test", "dhcp6_ia_pd_len", name, "dhcp6_ia_pd_len"),
					resource.TestCheckResourceAttrPair("data.opnsense_interfaces_assignment.test", "dhcp_vlan_priority", name, "dhcp_vlan_priority"),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAssignmentVlan + testAccAssignmentDhcpConfig(`
  dhcp_reject_from      = []
  dhcp_vlan_priority    = 0
  dhcp6_ia_pd_len       = "none"
  dhcp6_ia_pd_send_hint = false
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "dhcp_reject_from.#", "0"),
					resource.TestCheckResourceAttr(name, "dhcp_vlan_priority", "0"),
					resource.TestCheckResourceAttr(name, "dhcp6_ia_pd_len", "none"),
					resource.TestCheckResourceAttr(name, "dhcp6_ia_pd_send_hint", "false"),
					// Unset attributes keep the value from the previous apply.
					resource.TestCheckResourceAttr(name, "dhcp_alias_address", "192.0.2.10"),
					resource.TestCheckResourceAttr(name, "dhcp6_vlan_priority", "5"),
					resource.TestCheckResourceAttr(name, "vlan_hw_filter", "default"),
					resource.TestCheckResourceAttr(name, "hw_settings_overwrite", "true"),
					resource.TestCheckResourceAttr(name, "disable_checksum_offloading", "true"),
					resource.TestCheckResourceAttr(name, "dhcp6_request_dns", "true"),
				),
			},
			{
				// "" and -1 clear what an earlier apply set.
				Config: testAccAssignmentVlan + testAccAssignmentDhcpConfig(`
  dhcp_alias_address  = ""
  dhcp_alias_subnet   = -1
  dhcp6_vlan_priority = -1
  dhcp6_prefix_id     = ""
  dhcp6_assoc_pd      = -1
`) + `
data "opnsense_interfaces_assignment" "test" {
  id = opnsense_interfaces_assignment.test.id
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "dhcp_alias_address", ""),
					resource.TestCheckResourceAttr(name, "dhcp_alias_subnet", "-1"),
					resource.TestCheckResourceAttr(name, "dhcp6_vlan_priority", "-1"),
					resource.TestCheckResourceAttr(name, "dhcp6_prefix_id", ""),
					resource.TestCheckResourceAttr(name, "dhcp6_assoc_pd", "-1"),
					resource.TestCheckResourceAttr(name, "dhcp_vlan_priority", "0"),
					resource.TestCheckResourceAttr("data.opnsense_interfaces_assignment.test", "dhcp_alias_address", ""),
					resource.TestCheckResourceAttr("data.opnsense_interfaces_assignment.test", "dhcp6_vlan_priority", "-1"),
					resource.TestCheckResourceAttr("data.opnsense_interfaces_assignment.test", "dhcp6_assoc_pd", "-1"),
				),
			},
			{
				Config: testAccAssignmentVlan + testAccAssignmentDhcpConfig(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

func testAccAssignmentDhcpConfig(extra string) string {
	return `
resource "opnsense_interfaces_assignment" "test" {
  device      = opnsense_interfaces_vlan.assign.device
  description = "TFACC_DHCP"
  ipv4_type   = "dhcp"
  ipv6_type   = "dhcp6"
` + extra + `}
`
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
