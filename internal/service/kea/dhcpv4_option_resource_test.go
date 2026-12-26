package kea_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccKeaDhcpv4OptionResource(t *testing.T) {
	const res = "opnsense_kea_dhcpv4_option.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccKeaDhcpv4OptionConfig("0104c0000201", false, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(res, "id"),
					resource.TestCheckResourceAttr(res, "code", "43"),
					resource.TestCheckResourceAttr(res, "encoding", "hex"),
					resource.TestCheckResourceAttr(res, "data", "0104c0000201"),
					resource.TestCheckResourceAttr(res, "force", "false"),
					resource.TestCheckResourceAttr(res, "match_code", "-1"),
					resource.TestCheckResourceAttr(res, "match_encoding", ""),
					resource.TestCheckResourceAttr(res, "match_data", ""),
					checkDataSourcePairs("opnsense_kea_dhcpv4_option", "id", "code", "encoding", "data", "force", "match_code", "match_encoding", "match_data", "description"),
				),
			},
			{
				ResourceName:      res,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccKeaDhcpv4OptionConfig("0104c0000202", true, "ubnt"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "data", "0104c0000202"),
					resource.TestCheckResourceAttr(res, "force", "true"),
					resource.TestCheckResourceAttr(res, "match_code", "60"),
					resource.TestCheckResourceAttr(res, "match_encoding", "string"),
					resource.TestCheckResourceAttr(res, "match_data", "ubnt"),
					checkDataSourcePairs("opnsense_kea_dhcpv4_option", "match_code", "match_encoding", "match_data", "force"),
				),
			},
			// Dropping the match condition from config clears it again.
			{
				Config: testAccKeaDhcpv4OptionConfig("0104c0000202", true, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "match_code", "-1"),
					resource.TestCheckResourceAttr(res, "match_encoding", ""),
					resource.TestCheckResourceAttr(res, "match_data", ""),
				),
			},
		},
	})
}

func testAccKeaDhcpv4OptionConfig(data string, force bool, matchData string) string {
	match := ""
	if matchData != "" {
		match = fmt.Sprintf(`
  match_code     = 60
  match_encoding = "string"
  match_data     = %q`, matchData)
	}
	return fmt.Sprintf(`
resource "opnsense_kea_dhcpv4_option" "test" {
  code        = 43
  data        = %[1]q
  force       = %[2]t
  description = "tf-acc kea option 43"%[3]s
}
`, data, force, match) + dataSourceConfig("opnsense_kea_dhcpv4_option")
}
