package kea_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// checkDataSourcePairs compares every listed attribute of data.<typ>.test with <typ>.test.
func checkDataSourcePairs(typ string, attrs ...string) resource.TestCheckFunc {
	checks := make([]resource.TestCheckFunc, 0, len(attrs))
	for _, a := range attrs {
		checks = append(checks, resource.TestCheckResourceAttrPair("data."+typ+".test", a, typ+".test", a))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}

func dataSourceConfig(typ string) string {
	return fmt.Sprintf(`
data %[1]q "test" {
  id = %[1]s.test.id
}
`, typ)
}

func TestAccKeaDataSources(t *testing.T) {
	cases := []struct {
		typ      string
		preCheck func(*testing.T)
		config   string
		attrs    []string
	}{
		{
			typ:      "opnsense_kea_dhcpv4_subnet",
			preCheck: acctest.AccPreCheck,
			config:   testAccDhcpv4SubnetResourceConfig("192.168.210.0/24", "192.168.210.100 - 192.168.210.200", 3600, false, "192.168.210.1", "192.0.2.53", "tf-acc kea v4 subnet data source"),
			attrs: []string{"id", "subnet", "pools.#", "valid_lifetime", "match_client_id", "auto_collect", "routers.#", "static_routes.#",
				"dns_servers.#", "domain_name", "domain_search.#", "ntp_servers.#", "time_servers.#", "next_server", "tftp_server", "tftp_bootfile", "description"},
		},
		{
			typ:      "opnsense_kea_dhcpv4_reservation",
			preCheck: acctest.AccPreCheck,
			config:   testAccDhcpv4ReservationResourceConfig("192.168.211.0/24", "192.168.211.150", "aa:bb:cc:dd:ee:01", "tf-acc-ds", "tf-acc kea v4 reservation data source"),
			attrs:    []string{"id", "subnet_id", "ip_address", "mac_address", "hostname", "description"},
		},
		{
			typ:      "opnsense_kea_dhcpv6_subnet",
			preCheck: acctest.KeaDhcpv6PreCheck,
			config:   testAccDhcpv6SubnetResourceConfig("fd00:210::/64", "fd00:210::100-fd00:210::200", "wan", "tf-acc kea v6 subnet data source"),
			attrs:    []string{"id", "subnet", "allocator", "pd_allocator", "pools.#", "interface", "dns_servers.#", "domain_search.#", "description"},
		},
		{
			typ:      "opnsense_kea_dhcpv6_reservation",
			preCheck: acctest.KeaDhcpv6PreCheck,
			config:   testAccDhcpv6ReservationResourceConfig("fd00:211::/64", "fd00:211::150", "00:03:00:01:aa:bb:cc:dd:ee:01", "tf-acc-ds-v6", "tf-acc kea v6 reservation data source"),
			attrs:    []string{"id", "subnet_id", "ip_address", "duid", "hostname", "domain_search.#", "description"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.typ, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { tc.preCheck(t) },
				ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config: tc.config + dataSourceConfig(tc.typ),
					Check:  checkDataSourcePairs(tc.typ, tc.attrs...),
				}},
			})
		})
	}
}

func TestAccKeaDataSources_NotFound(t *testing.T) {
	for _, typ := range []string{"opnsense_kea_dhcpv4_subnet", "opnsense_kea_dhcpv4_reservation", "opnsense_kea_dhcpv6_subnet", "opnsense_kea_dhcpv6_reservation"} {
		t.Run(typ, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { acctest.AccPreCheck(t) },
				ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:      fmt.Sprintf(`data %q "test" { id = "00000000-0000-0000-0000-000000000000" }`, typ),
					ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
				}},
			})
		})
	}
}
