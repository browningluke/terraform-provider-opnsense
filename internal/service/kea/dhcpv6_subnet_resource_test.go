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
