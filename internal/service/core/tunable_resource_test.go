package core_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccSystemTunableResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccSystemTunableConfig("7201000", "tf-acc keepidle"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_system_tunable.test", "tunable", "net.inet.tcp.keepidle"),
					resource.TestCheckResourceAttr("opnsense_system_tunable.test", "value", "7201000"),
					resource.TestCheckResourceAttr("opnsense_system_tunable.test", "description", "tf-acc keepidle"),
					resource.TestCheckResourceAttrSet("opnsense_system_tunable.test", "id"),
					resource.TestCheckResourceAttrPair("data.opnsense_system_tunable.test", "value", "opnsense_system_tunable.test", "value"),
					resource.TestCheckResourceAttrPair("data.opnsense_system_tunable.test", "description", "opnsense_system_tunable.test", "description"),
					resource.TestCheckResourceAttrPair("data.opnsense_system_tunable.test", "default_value", "opnsense_system_tunable.test", "default_value"),
					resource.TestCheckResourceAttrPair("data.opnsense_system_tunable.test", "type", "opnsense_system_tunable.test", "type"),
				),
			},
			{
				ResourceName:      "opnsense_system_tunable.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccSystemTunableConfig("7202000", "tf-acc changed"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_system_tunable.test", "value", "7202000"),
					resource.TestCheckResourceAttr("opnsense_system_tunable.test", "description", "tf-acc changed"),
				),
			},
			{
				// Omitting value resets it to ""; an omitted description keeps the current one.
				Config: `resource "opnsense_system_tunable" "test" {
  tunable = "net.inet.tcp.keepidle"
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_system_tunable.test", "value", ""),
					resource.TestCheckResourceAttr("opnsense_system_tunable.test", "description", "tf-acc changed"),
				),
			},
		},
	})
}

// Without a description OPNsense fills in the kernel's description of the sysctl.
func TestAccSystemTunableResource_minimal(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `resource "opnsense_system_tunable" "test" {
  tunable = "net.inet.tcp.keepintvl"
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_system_tunable.test", "value", ""),
					resource.TestMatchResourceAttr("opnsense_system_tunable.test", "description", regexp.MustCompile(".")),
				),
			},
		},
	})
}

func testAccSystemTunableConfig(value, description string) string {
	return fmt.Sprintf(`
resource "opnsense_system_tunable" "test" {
  tunable     = "net.inet.tcp.keepidle"
  value       = %[1]q
  description = %[2]q
}

data "opnsense_system_tunable" "test" {
  id = opnsense_system_tunable.test.id
}
`, value, description)
}

// A missing tunable is an error for the data source, not an empty result.
func TestAccSystemTunableDataSource_NotFound(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
data "opnsense_system_tunable" "test" {
  id = "00000000-0000-0000-0000-000000000000"
}
`,
				ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
			},
		},
	})
}
