package diagnostics_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The test VM has system health enabled (OPNsense's default); the last step
// puts that back.
func TestAccDiagnosticsSystemHealthResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.MinVersionPreCheck(t, "26.7") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_diagnostics_systemhealth" "test" {}`,
				ResourceName:       "opnsense_diagnostics_systemhealth.test",
				ImportState:        true,
				ImportStateId:      "diagnostics_systemhealth",
				ImportStatePersist: true,
			},
			{
				Config: testAccDiagnosticsSystemHealthConfig(false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_diagnostics_systemhealth.test", "enabled", "false"),
					resource.TestCheckResourceAttrPair("data.opnsense_diagnostics_systemhealth.test", "enabled", "opnsense_diagnostics_systemhealth.test", "enabled"),
					resource.TestCheckResourceAttrPair("data.opnsense_diagnostics_systemhealth.test", "id", "opnsense_diagnostics_systemhealth.test", "id"),
				),
			},
			{
				Config: testAccDiagnosticsSystemHealthConfig(true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_diagnostics_systemhealth.test", "enabled", "true"),
					resource.TestCheckResourceAttr("data.opnsense_diagnostics_systemhealth.test", "enabled", "true"),
				),
			},
		},
	})
}

func TestAccDiagnosticsSystemHealthResource_CreateBlocked(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.MinVersionPreCheck(t, "26.7") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_diagnostics_systemhealth" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}

func testAccDiagnosticsSystemHealthConfig(enabled bool) string {
	return fmt.Sprintf(`
resource "opnsense_diagnostics_systemhealth" "test" {
  enabled = %t
}

data "opnsense_diagnostics_systemhealth" "test" {
  depends_on = [opnsense_diagnostics_systemhealth.test]
}
`, enabled)
}
