package firewall_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccFirewallCategoryResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccFirewallCategoryConfig("tf-acc-category", `color = "ff0000"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_category.test", "name", "tf-acc-category"),
					resource.TestCheckResourceAttr("opnsense_firewall_category.test", "color", "ff0000"),
					resource.TestCheckResourceAttr("opnsense_firewall_category.test", "auto", "false"),
					resource.TestCheckResourceAttrSet("opnsense_firewall_category.test", "id"),
					resource.TestCheckResourceAttrPair("data.opnsense_firewall_category.test", "name", "opnsense_firewall_category.test", "name"),
					resource.TestCheckResourceAttrPair("data.opnsense_firewall_category.test", "color", "opnsense_firewall_category.test", "color"),
					resource.TestCheckResourceAttrPair("data.opnsense_firewall_category.test", "auto", "opnsense_firewall_category.test", "auto"),
				),
			},
			{
				ResourceName:      "opnsense_firewall_category.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccFirewallCategoryConfig("tf-acc-category-upd", `color = "00ff7f"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_category.test", "name", "tf-acc-category-upd"),
					resource.TestCheckResourceAttr("opnsense_firewall_category.test", "color", "00ff7f"),
					resource.TestCheckResourceAttr("data.opnsense_firewall_category.test", "color", "00ff7f"),
				),
			},
			// Dropping color from the config clears it on the firewall.
			{
				Config: testAccFirewallCategoryConfig("tf-acc-category-upd", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_category.test", "color", ""),
					resource.TestCheckResourceAttr("data.opnsense_firewall_category.test", "color", ""),
				),
			},
		},
	})
}

// Only the required name: the defaults must read back without a diff.
func TestAccFirewallCategoryResource_Defaults(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccFirewallCategoryConfig("tf-acc-category-min", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_category.test", "color", ""),
					resource.TestCheckResourceAttr("opnsense_firewall_category.test", "auto", "false"),
				),
			},
			{
				Config:   testAccFirewallCategoryConfig("tf-acc-category-min", ""),
				PlanOnly: true,
			},
		},
	})
}

func TestAccFirewallCategoryDataSource_NotFound(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `data "opnsense_firewall_category" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
				ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
			},
		},
	})
}

func testAccFirewallCategoryConfig(name, extra string) string {
	return fmt.Sprintf(`
resource "opnsense_firewall_category" "test" {
  name = %[1]q
  %[2]s
}

data "opnsense_firewall_category" "test" {
  id = opnsense_firewall_category.test.id
}
`, name, extra)
}
