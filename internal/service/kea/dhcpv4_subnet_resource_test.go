package kea_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestAccKeaDhcpv4SubnetResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccDhcpv4SubnetResourceConfig(
					"192.168.200.0/24",
					"192.168.200.100 - 192.168.200.200",
					86400,
					false,
					"192.168.200.1",
					"8.8.8.8",
					"Test Kea DHCPv4 Subnet",
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "subnet", "192.168.200.0/24"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "pools.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_kea_dhcpv4_subnet.test", "pools.*", "192.168.200.100 - 192.168.200.200"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "valid_lifetime", "86400"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "match_client_id", "true"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "auto_collect", "false"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "routers.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_kea_dhcpv4_subnet.test", "routers.*", "192.168.200.1"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "dns_servers.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_kea_dhcpv4_subnet.test", "dns_servers.*", "8.8.8.8"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "description", "Test Kea DHCPv4 Subnet"),
					resource.TestCheckResourceAttrSet("opnsense_kea_dhcpv4_subnet.test", "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "opnsense_kea_dhcpv4_subnet.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: testAccDhcpv4SubnetResourceConfig(
					"192.168.200.0/24",
					"192.168.200.100 - 192.168.200.150",
					43200,
					false,
					"192.168.200.1",
					"8.8.8.8",
					"Test Kea DHCPv4 Subnet Updated",
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "pools.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_kea_dhcpv4_subnet.test", "pools.*", "192.168.200.100 - 192.168.200.150"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "valid_lifetime", "43200"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "description", "Test Kea DHCPv4 Subnet Updated"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccDhcpv4SubnetResourceConfig(subnet, pool string, validLifetime int, autoCollect bool, router, dns, description string) string {
	return fmt.Sprintf(`
resource "opnsense_kea_dhcpv4_subnet" "test" {
  subnet         = %[1]q
  pools          = [%[2]q]
  valid_lifetime = %[3]d
  auto_collect   = %[4]t
  routers        = [%[5]q]
  dns_servers    = [%[6]q]
  description    = %[7]q
}
`, subnet, pool, validLifetime, autoCollect, router, dns, description)
}

// TestAccKeaDhcpv4SubnetResourceFields covers the option data and allocator
// attributes. The last step leaves them out of the config: they keep their
// values in OPNsense, so the plan is empty (a provider upgrade must not reset them).
func TestAccKeaDhcpv4SubnetResourceFields(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDhcpv4SubnetResourceFieldsConfig(`
  allocator         = "random"
  v6_only_preferred = 1800
  classless_static_routes = [
    { destination_network = "10.10.0.0/16", router_ip = "192.168.201.1" },
  ]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "valid_lifetime", "7200"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "allocator", "random"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "v6_only_preferred", "1800"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "classless_static_routes.#", "1"),
				),
			},
			{
				ResourceName:      "opnsense_kea_dhcpv4_subnet.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDhcpv4SubnetResourceFieldsConfig(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "allocator", "random"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "classless_static_routes.#", "1"),
				),
			},
			{
				Config: testAccDhcpv4SubnetResourceFieldsConfig(`
  allocator               = ""
  v6_only_preferred       = -1
  classless_static_routes = []`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "allocator", ""),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "v6_only_preferred", "-1"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "classless_static_routes.#", "0"),
				),
			},
		},
	})
}

// TestAccKeaDhcpv4SubnetResource_since267 covers the attributes OPNsense 26.7
// added: the interface binding, the match condition, ping check and subnet_id.
func TestAccKeaDhcpv4SubnetResource_since267(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.MinVersionPreCheck(t, "26.7") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDhcpv4SubnetResourceFieldsConfig(`
  interface      = "wan"
  ping_check     = true
  subnet_id      = 4242
  match_code     = 60
  match_encoding = "string"
  match_data     = "ubnt"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "interface", "wan"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ping_check", "true"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "subnet_id", "4242"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "match_code", "60"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "match_data", "ubnt"),
				),
			},
			{
				ResourceName:      "opnsense_kea_dhcpv4_subnet.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDhcpv4SubnetResourceFieldsConfig(`
  subnet_id = 4242`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ping_check", "true"),
			},
		},
	})
}

func testAccDhcpv4SubnetResourceFieldsConfig(extra string) string {
	return fmt.Sprintf(`
resource "opnsense_kea_dhcpv4_subnet" "test" {
  subnet         = "192.168.201.0/24"
  pools          = ["192.168.201.100 - 192.168.201.200"]
  auto_collect   = false
  description    = "Test Kea DHCPv4 Subnet fields"
  valid_lifetime = 7200
%s
}
`, extra)
}

func TestAccKeaDhcpv4SubnetResourceDdns(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.MinVersionPreCheck(t, "26.7") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDhcpv4SubnetResourceDdnsConfig("ddns.example.com", 53530, "hmac-sha512", "no-check-with-dhcid"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_forward_zone", "ddns.example.com"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_reverse_zone", "201.168.192.in-addr.arpa"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_dns_server", "127.0.0.1"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_dns_port", "53530"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_domain_key_name", "test-key"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_domain_key_algorithm", "hmac-sha512"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_override_client_update", "true"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_conflict_resolution_mode", "no-check-with-dhcid"),
					resource.TestCheckNoResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_domain_key_secret_wo"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "valid_lifetime", "7200"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "classless_static_routes.#", "1"),
					resource.TestCheckResourceAttrSet("opnsense_kea_dhcpv4_subnet.test", "subnet_id"),
				),
			},
			{
				ResourceName:            "opnsense_kea_dhcpv4_subnet.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"ddns_domain_key_secret_wo_version"},
			},
			{
				Config: testAccDhcpv4SubnetResourceDdnsConfig("ddns2.example.com", -1, "hmac-sha256", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_forward_zone", "ddns2.example.com"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_dns_port", "-1"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_domain_key_algorithm", "hmac-sha256"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_conflict_resolution_mode", ""),
				),
			},
			// Leaving the DDNS and other newer attributes out keeps their values
			// (empty plan), so a provider upgrade does not reset them.
			{
				Config: `
resource "opnsense_kea_dhcpv4_subnet" "test" {
  subnet         = "192.168.201.0/24"
  pools          = ["192.168.201.100 - 192.168.201.200"]
  auto_collect   = false
  description    = "Test Kea DHCPv4 Subnet DDNS"
  valid_lifetime = 7200

  ddns_domain_key_secret_wo_version = 1
}
`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_forward_zone", "ddns2.example.com"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_domain_key_algorithm", "hmac-sha256"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "classless_static_routes.#", "1"),
				),
			},
		},
	})
}

func testAccDhcpv4SubnetResourceDdnsConfig(zone string, port int, algorithm, conflictMode string) string {
	return fmt.Sprintf(`
resource "opnsense_kea_dhcpv4_subnet" "test" {
  subnet       = "192.168.201.0/24"
  pools        = ["192.168.201.100 - 192.168.201.200"]
  auto_collect = false
  description  = "Test Kea DHCPv4 Subnet DDNS"

  ddns_forward_zone             = %[1]q
  ddns_reverse_zone             = "201.168.192.in-addr.arpa"
  ddns_qualifying_suffix        = %[1]q
  ddns_dns_server               = "127.0.0.1"
  ddns_dns_port                 = %[2]d
  ddns_domain_key_name          = "test-key"
  ddns_domain_key_secret_wo         = "c2VjcmV0LXNlY3JldC1zZWNyZXQ="
  ddns_domain_key_secret_wo_version = 1
  valid_lifetime                    = 7200
  classless_static_routes = [
    { destination_network = "10.10.0.0/16", router_ip = "192.168.201.1" },
  ]
  ddns_domain_key_algorithm     = %[3]q
  ddns_override_client_update   = true
  ddns_conflict_resolution_mode = %[4]q
}
`, zone, port, algorithm, conflictMode)
}
