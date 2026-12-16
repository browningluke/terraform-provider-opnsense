package kea_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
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
