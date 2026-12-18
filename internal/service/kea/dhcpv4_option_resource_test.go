package kea_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccKeaDhcpv4OptionResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccKeaDhcpv4OptionConfig("0104c0000201", false, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("opnsense_kea_dhcpv4_option.test", "id"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_option.test", "code", "43"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_option.test", "encoding", "hex"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_option.test", "data", "0104c0000201"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_option.test", "force", "false"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_option.test", "match_code", "-1"),
					resource.TestCheckResourceAttr("data.opnsense_kea_dhcpv4_option.test", "description", "tf test option 43"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "opnsense_kea_dhcpv4_option.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing (add a match condition)
			{
				Config: testAccKeaDhcpv4OptionConfig("0104c0000202", true, "ubnt"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_option.test", "data", "0104c0000202"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_option.test", "force", "true"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_option.test", "match_code", "60"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_option.test", "match_encoding", "string"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_option.test", "match_data", "ubnt"),
				),
			},
			// Delete testing automatically occurs in TestCase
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
  description = "tf test option 43"%[3]s
}



data "opnsense_kea_dhcpv4_option" "test" {
  id = opnsense_kea_dhcpv4_option.test.id
}
`, data, force, match)
}
