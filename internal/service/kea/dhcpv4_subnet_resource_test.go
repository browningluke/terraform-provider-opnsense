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

// Issue #258: the search list keeps the configured order across unrelated updates, and the
// data source reads the same order and valid_lifetime as the resource.
func TestAccKeaDhcpv4SubnetResource_DomainSearchOrder(t *testing.T) {
	const res, ds = "opnsense_kea_dhcpv4_subnet.test", "data.opnsense_kea_dhcpv4_subnet.test"
	order := []string{"c.example.org", "a.example.org", "b.example.org"}
	checks := []resource.TestCheckFunc{
		resource.TestCheckResourceAttr(res, "domain_search.#", "3"),
		resource.TestCheckResourceAttrPair(ds, "valid_lifetime", res, "valid_lifetime"),
		resource.TestCheckResourceAttr(ds, "valid_lifetime", "14400"),
	}
	for i, d := range order {
		checks = append(checks,
			resource.TestCheckResourceAttr(res, fmt.Sprintf("domain_search.%d", i), d),
			resource.TestCheckResourceAttr(ds, fmt.Sprintf("domain_search.%d", i), d))
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: testAccDhcpv4SubnetDomainSearchConfig("first"), Check: resource.ComposeAggregateTestCheckFunc(checks...)},
			{Config: testAccDhcpv4SubnetDomainSearchConfig("second"), Check: resource.ComposeAggregateTestCheckFunc(checks...)},
			{ResourceName: res, ImportState: true, ImportStateVerify: true},
		},
	})
}

func testAccDhcpv4SubnetDomainSearchConfig(description string) string {
	return fmt.Sprintf(`
resource "opnsense_kea_dhcpv4_subnet" "test" {
  subnet         = "192.0.2.0/24"
  valid_lifetime = 14400
  domain_search  = ["c.example.org", "a.example.org", "b.example.org"]
  description    = %q
}

data "opnsense_kea_dhcpv4_subnet" "test" {
  id = opnsense_kea_dhcpv4_subnet.test.id
}
`, description)
}

// The attributes added after v0.28: unset keeps the firewall's value, so
// dropping them from config plans nothing.
func TestAccKeaDhcpv4SubnetResource_Fields(t *testing.T) {
	const res = "opnsense_kea_dhcpv4_subnet.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDhcpv4SubnetFieldsConfig(`
  options                 = [opnsense_kea_dhcpv4_option.test.id]
  allocator               = "random"
  classless_static_routes = [{ destination_network = "198.51.100.0/24", router_ip = "192.168.212.1" }]
  v6_only_preferred       = 1800
  v4_dnr                  = "100, dot1.example.org., 192.0.2.53, alpn=dot"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(res, "options.0", "opnsense_kea_dhcpv4_option.test", "id"),
					resource.TestCheckResourceAttr(res, "allocator", "random"),
					resource.TestCheckResourceAttr(res, "classless_static_routes.#", "1"),
					resource.TestCheckResourceAttr(res, "classless_static_routes.0.destination_network", "198.51.100.0/24"),
					resource.TestCheckResourceAttr(res, "classless_static_routes.0.router_ip", "192.168.212.1"),
					resource.TestCheckResourceAttr(res, "v6_only_preferred", "1800"),
					resource.TestCheckResourceAttr(res, "v4_dnr", "100, dot1.example.org., 192.0.2.53, alpn=dot"),
					checkDataSourcePairs("opnsense_kea_dhcpv4_subnet", "options.#", "allocator", "ping_check", "interface", "match_code",
						"match_encoding", "match_data", "subnet_id", "classless_static_routes.#", "v6_only_preferred", "v4_dnr"),
				),
			},
			{ResourceName: res, ImportState: true, ImportStateVerify: true},
			{
				Config: testAccDhcpv4SubnetFieldsConfig(`
  options                 = []
  allocator               = ""
  classless_static_routes = [
    { destination_network = "198.51.100.0/24", router_ip = "192.168.212.1" },
    { destination_network = "203.0.113.0/24", router_ip = "192.168.212.2" },
  ]
  v6_only_preferred = -1
  v4_dnr            = ""`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "options.#", "0"),
					resource.TestCheckResourceAttr(res, "allocator", ""),
					resource.TestCheckResourceAttr(res, "classless_static_routes.#", "2"),
					resource.TestCheckResourceAttr(res, "v6_only_preferred", "-1"),
					resource.TestCheckResourceAttr(res, "v4_dnr", ""),
				),
			},
			{
				Config:           testAccDhcpv4SubnetFieldsConfig(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
			},
		},
	})
}

func TestAccKeaDhcpv4SubnetResource_Fields267(t *testing.T) {
	const res = "opnsense_kea_dhcpv4_subnet.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.MinVersionPreCheck(t, "26.7.9") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDhcpv4SubnetFieldsConfig(`
  interface      = "wan"
  match_code     = 60
  match_encoding = "string"
  match_data     = "tf-acc"
  ping_check     = true
  subnet_id      = 4242`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "interface", "wan"),
					resource.TestCheckResourceAttr(res, "match_code", "60"),
					resource.TestCheckResourceAttr(res, "match_encoding", "string"),
					resource.TestCheckResourceAttr(res, "match_data", "tf-acc"),
					resource.TestCheckResourceAttr(res, "ping_check", "true"),
					resource.TestCheckResourceAttr(res, "subnet_id", "4242"),
				),
			},
			{ResourceName: res, ImportState: true, ImportStateVerify: true},
			{
				Config: testAccDhcpv4SubnetFieldsConfig(`
  interface      = ""
  match_code     = -1
  match_encoding = ""
  match_data     = ""
  ping_check     = false`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "interface", ""),
					resource.TestCheckResourceAttr(res, "match_code", "-1"),
					resource.TestCheckResourceAttr(res, "ping_check", "false"),
					resource.TestCheckResourceAttr(res, "subnet_id", "4242"),
				),
			},
			{
				Config:           testAccDhcpv4SubnetFieldsConfig(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
			},
		},
	})
}

// A subnet created without the new attributes gets OPNsense's defaults.
func testAccDhcpv4SubnetFieldsConfig(fields string) string {
	return fmt.Sprintf(`
resource "opnsense_kea_dhcpv4_option" "test" {
  code        = 43
  data        = "0104c0000201"
  description = "tf-acc kea subnet fields option"
}

resource "opnsense_kea_dhcpv4_subnet" "test" {
  subnet      = "192.168.212.0/24"
  description = "tf-acc kea subnet fields"%s
}
`, fields) + dataSourceConfig("opnsense_kea_dhcpv4_subnet")
}

// Thomas's go#146 finding: an update that doesn't mention the ddns_*
// attributes must keep them (step 3 changes only the description).
func TestAccKeaDhcpv4SubnetResource_Ddns(t *testing.T) {
	const res = "opnsense_kea_dhcpv4_subnet.test"
	set := `
  ddns_forward_zone             = "home.arpa."
  ddns_reverse_zone             = "217.168.192.in-addr.arpa."
  ddns_qualifying_suffix        = "home.arpa."
  ddns_dns_server               = "192.0.2.53"
  ddns_dns_port                 = 5353
  ddns_domain_key_name          = "tf-acc-key"
  ddns_domain_key_secret        = "c2VjcmV0c2VjcmV0c2VjcmV0"
  ddns_domain_key_algorithm     = "hmac-sha256"
  ddns_override_no_update       = true
  ddns_override_client_update   = true
  ddns_update_on_renew          = true
  ddns_conflict_resolution_mode = "no-check-with-dhcid"`
	checks := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(res, "ddns_forward_zone", "home.arpa."),
		resource.TestCheckResourceAttr(res, "ddns_reverse_zone", "217.168.192.in-addr.arpa."),
		resource.TestCheckResourceAttr(res, "ddns_qualifying_suffix", "home.arpa."),
		resource.TestCheckResourceAttr(res, "ddns_dns_server", "192.0.2.53"),
		resource.TestCheckResourceAttr(res, "ddns_dns_port", "5353"),
		resource.TestCheckResourceAttr(res, "ddns_domain_key_name", "tf-acc-key"),
		resource.TestCheckResourceAttr(res, "ddns_domain_key_secret", "c2VjcmV0c2VjcmV0c2VjcmV0"),
		resource.TestCheckResourceAttr(res, "ddns_domain_key_algorithm", "hmac-sha256"),
		resource.TestCheckResourceAttr(res, "ddns_override_no_update", "true"),
		resource.TestCheckResourceAttr(res, "ddns_override_client_update", "true"),
		resource.TestCheckResourceAttr(res, "ddns_update_on_renew", "true"),
		resource.TestCheckResourceAttr(res, "ddns_conflict_resolution_mode", "no-check-with-dhcid"),
		checkDataSourcePairs("opnsense_kea_dhcpv4_subnet", "ddns_forward_zone", "ddns_reverse_zone", "ddns_qualifying_suffix", "ddns_dns_server",
			"ddns_dns_port", "ddns_domain_key_name", "ddns_domain_key_algorithm", "ddns_override_no_update", "ddns_override_client_update",
			"ddns_update_on_renew", "ddns_conflict_resolution_mode", "description"),
	)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: testAccDhcpv4SubnetDdnsConfig("first", set), Check: checks},
			{ResourceName: res, ImportState: true, ImportStateVerify: true},
			{Config: testAccDhcpv4SubnetDdnsConfig("second", ""), Check: checks},
			{
				Config: testAccDhcpv4SubnetDdnsConfig("second", `
  ddns_forward_zone             = ""
  ddns_reverse_zone             = ""
  ddns_qualifying_suffix        = ""
  ddns_dns_server               = ""
  ddns_dns_port                 = -1
  ddns_domain_key_name          = ""
  ddns_domain_key_secret        = ""
  ddns_domain_key_algorithm     = ""
  ddns_override_no_update       = false
  ddns_override_client_update   = false
  ddns_update_on_renew          = false
  ddns_conflict_resolution_mode = ""`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "ddns_forward_zone", ""),
					resource.TestCheckResourceAttr(res, "ddns_dns_port", "-1"),
					resource.TestCheckResourceAttr(res, "ddns_domain_key_secret", ""),
					resource.TestCheckResourceAttr(res, "ddns_update_on_renew", "false"),
					resource.TestCheckResourceAttr(res, "ddns_conflict_resolution_mode", ""),
				),
			},
			{
				Config:           testAccDhcpv4SubnetDdnsConfig("second", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
			},
		},
	})
}

func testAccDhcpv4SubnetDdnsConfig(description, fields string) string {
	return fmt.Sprintf(`
resource "opnsense_kea_dhcpv4_subnet" "test" {
  subnet      = "192.168.217.0/24"
  description = %q%s
}
`, description, fields) + dataSourceConfig("opnsense_kea_dhcpv4_subnet")
}
