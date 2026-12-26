package kea_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestAccKeaDhcpv6SubnetResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.KeaDhcpv6PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccDhcpv6SubnetResourceConfig(
					"fd00:200::/64",
					"fd00:200::100-fd00:200::200",
					"wan",
					"Test Kea DHCPv6 Subnet",
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "subnet", "fd00:200::/64"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "pools.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_kea_dhcpv6_subnet.test", "pools.*", "fd00:200::100-fd00:200::200"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "interface", "wan"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "description", "Test Kea DHCPv6 Subnet"),
					resource.TestCheckResourceAttrSet("opnsense_kea_dhcpv6_subnet.test", "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "opnsense_kea_dhcpv6_subnet.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: testAccDhcpv6SubnetResourceConfig(
					"fd00:200::/64",
					"fd00:200::100-fd00:200::150",
					"wan",
					"Test Kea DHCPv6 Subnet Updated",
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "pools.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_kea_dhcpv6_subnet.test", "pools.*", "fd00:200::100-fd00:200::150"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "description", "Test Kea DHCPv6 Subnet Updated"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccDhcpv6SubnetResourceConfig(subnet, pool, iface, description string) string {
	return fmt.Sprintf(`
resource "opnsense_kea_dhcpv6_subnet" "test" {
  subnet      = %[1]q
  pools       = [%[2]q]
  interface   = %[3]q
  description = %[4]q
}
`, subnet, pool, iface, description)
}

// The attributes added after v0.28: unset keeps the firewall's value, so
// dropping them from config plans nothing.
func TestAccKeaDhcpv6SubnetResource_Fields(t *testing.T) {
	const res = "opnsense_kea_dhcpv6_subnet.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.KeaDhcpv6PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDhcpv6SubnetFieldsConfig(`
  auto_collect   = true
  v6_dnr         = "100, dot1.example.org., 2001:db8::53, alpn=dot"
  valid_lifetime = 7200
  options        = [opnsense_kea_dhcpv6_option.test.id]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "auto_collect", "true"),
					resource.TestCheckResourceAttr(res, "v6_dnr", "100, dot1.example.org., 2001:db8::53, alpn=dot"),
					resource.TestCheckResourceAttr(res, "valid_lifetime", "7200"),
					resource.TestCheckResourceAttrPair(res, "options.0", "opnsense_kea_dhcpv6_option.test", "id"),
					checkDataSourcePairs("opnsense_kea_dhcpv6_subnet", "auto_collect", "v6_dnr", "valid_lifetime", "subnet_id", "options.#"),
				),
			},
			{ResourceName: res, ImportState: true, ImportStateVerify: true},
			{
				Config: testAccDhcpv6SubnetFieldsConfig(`
  auto_collect   = false
  v6_dnr         = ""
  valid_lifetime = -1
  options        = []`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "auto_collect", "false"),
					resource.TestCheckResourceAttr(res, "v6_dnr", ""),
					resource.TestCheckResourceAttr(res, "valid_lifetime", "-1"),
					resource.TestCheckResourceAttr(res, "options.#", "0"),
				),
			},
			{
				Config:           testAccDhcpv6SubnetFieldsConfig(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
			},
		},
	})
}

func TestAccKeaDhcpv6SubnetResource_SubnetId(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.MinVersionPreCheck(t, "26.7.2")
			acctest.KeaDhcpv6PreCheck(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDhcpv6SubnetFieldsConfig(`
  subnet_id = 4243`),
				Check: resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "subnet_id", "4243"),
			},
			{
				Config:           testAccDhcpv6SubnetFieldsConfig(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
			},
		},
	})
}

func testAccDhcpv6SubnetFieldsConfig(fields string) string {
	return fmt.Sprintf(`
resource "opnsense_kea_dhcpv6_option" "test" {
  code        = 23
  encoding    = "ipv6-address"
  data        = "2001:db8::53"
  description = "tf-acc kea v6 subnet fields option"
}

resource "opnsense_kea_dhcpv6_subnet" "test" {
  subnet      = "fd00:212::/64"
  interface   = "wan"
  description = "tf-acc kea v6 subnet fields"%s
}
`, fields) + dataSourceConfig("opnsense_kea_dhcpv6_subnet")
}

// An update that doesn't mention the ddns_* attributes keeps them (step 3).
func TestAccKeaDhcpv6SubnetResource_Ddns(t *testing.T) {
	const res = "opnsense_kea_dhcpv6_subnet.test"
	checks := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(res, "ddns_forward_zone", "home.arpa."),
		resource.TestCheckResourceAttr(res, "ddns_reverse_zone", "5.1.2.0.0.0.d.f.ip6.arpa."),
		resource.TestCheckResourceAttr(res, "ddns_dns_server", "2001:db8::53"),
		resource.TestCheckResourceAttr(res, "ddns_dns_port", "5353"),
		resource.TestCheckResourceAttr(res, "ddns_domain_key_algorithm", "hmac-sha512"),
		resource.TestCheckResourceAttr(res, "ddns_update_on_renew", "true"),
		resource.TestCheckResourceAttr(res, "ddns_conflict_resolution_mode", "check-exists-with-dhcid"),
		checkDataSourcePairs("opnsense_kea_dhcpv6_subnet", subnetDdnsDataSourceAttrs...),
	)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.KeaDhcpv6PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDhcpv6SubnetDdnsConfig("first", `
  ddns_forward_zone             = "home.arpa."
  ddns_reverse_zone             = "5.1.2.0.0.0.d.f.ip6.arpa."
  ddns_dns_server               = "2001:db8::53"
  ddns_dns_port                 = 5353
  ddns_domain_key_name          = "tf-acc-key"
  ddns_domain_key_secret        = "c2VjcmV0c2VjcmV0c2VjcmV0"
  ddns_domain_key_algorithm     = "hmac-sha512"
  ddns_update_on_renew          = true
  ddns_conflict_resolution_mode = "check-exists-with-dhcid"`),
				Check: checks,
			},
			{ResourceName: res, ImportState: true, ImportStateVerify: true},
			{Config: testAccDhcpv6SubnetDdnsConfig("second", ""), Check: checks},
			{
				Config: testAccDhcpv6SubnetDdnsConfig("second", `
  ddns_forward_zone             = ""
  ddns_reverse_zone             = ""
  ddns_dns_server               = ""
  ddns_dns_port                 = -1
  ddns_domain_key_name          = ""
  ddns_domain_key_secret        = ""
  ddns_domain_key_algorithm     = ""
  ddns_update_on_renew          = false
  ddns_conflict_resolution_mode = ""`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "ddns_forward_zone", ""),
					resource.TestCheckResourceAttr(res, "ddns_dns_port", "-1"),
					resource.TestCheckResourceAttr(res, "ddns_conflict_resolution_mode", ""),
				),
			},
			{
				Config:           testAccDhcpv6SubnetDdnsConfig("second", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
			},
		},
	})
}

var subnetDdnsDataSourceAttrs = []string{"ddns_forward_zone", "ddns_reverse_zone", "ddns_qualifying_suffix", "ddns_dns_server", "ddns_dns_port",
	"ddns_domain_key_name", "ddns_domain_key_algorithm", "ddns_override_no_update", "ddns_override_client_update", "ddns_update_on_renew",
	"ddns_conflict_resolution_mode"}

func testAccDhcpv6SubnetDdnsConfig(description, fields string) string {
	return fmt.Sprintf(`
resource "opnsense_kea_dhcpv6_subnet" "test" {
  subnet      = "fd00:215::/64"
  interface   = "wan"
  description = %q%s
}
`, description, fields) + dataSourceConfig("opnsense_kea_dhcpv6_subnet")
}
