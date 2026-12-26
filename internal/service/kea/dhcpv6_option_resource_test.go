package kea_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccKeaDhcpv6OptionResource(t *testing.T) {
	const res = "opnsense_kea_dhcpv6_option.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccKeaDhcpv6OptionConfig("2001:db8::53", false, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(res, "id"),
					resource.TestCheckResourceAttr(res, "code", "23"),
					resource.TestCheckResourceAttr(res, "encoding", "ipv6-address"),
					resource.TestCheckResourceAttr(res, "data", "2001:db8::53"),
					resource.TestCheckResourceAttr(res, "force", "false"),
					resource.TestCheckResourceAttr(res, "match_code", "-1"),
					resource.TestCheckResourceAttr(res, "match_encoding", ""),
					resource.TestCheckResourceAttr(res, "match_data", ""),
					checkDataSourcePairs("opnsense_kea_dhcpv6_option", "id", "code", "encoding", "data", "force", "match_code", "match_encoding", "match_data", "description"),
				),
			},
			{
				ResourceName:      res,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccKeaDhcpv6OptionConfig("2001:db8::54", true, "75626e74"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "data", "2001:db8::54"),
					resource.TestCheckResourceAttr(res, "force", "true"),
					resource.TestCheckResourceAttr(res, "match_code", "16"),
					resource.TestCheckResourceAttr(res, "match_encoding", "hex"),
					resource.TestCheckResourceAttr(res, "match_data", "75626e74"),
					checkDataSourcePairs("opnsense_kea_dhcpv6_option", "match_code", "match_encoding", "match_data", "force"),
				),
			},
			// Dropping the match condition from config clears it again.
			{
				Config: testAccKeaDhcpv6OptionConfig("2001:db8::54", true, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "match_code", "-1"),
					resource.TestCheckResourceAttr(res, "match_encoding", ""),
					resource.TestCheckResourceAttr(res, "match_data", ""),
				),
			},
		},
	})
}

func testAccKeaDhcpv6OptionConfig(data string, force bool, matchData string) string {
	match := ""
	if matchData != "" {
		match = fmt.Sprintf(`
  match_code     = 16
  match_encoding = "hex"
  match_data     = %q`, matchData)
	}
	return fmt.Sprintf(`
resource "opnsense_kea_dhcpv6_option" "test" {
  code        = 23
  encoding    = "ipv6-address"
  data        = %[1]q
  force       = %[2]t
  description = "tf-acc kea option 23"%[3]s
}
`, data, force, match) + dataSourceConfig("opnsense_kea_dhcpv6_option")
}
