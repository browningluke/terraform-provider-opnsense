package hwprobe_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func hwprobePreCheck(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-hw-probe", "/api/hwprobe/general/get")
}

// The test VM has HW-Probe disabled; the last step puts that back.
func TestAccHwprobeSettingsResource(t *testing.T) {
	hwprobePreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_hwprobe_settings" "test" {}`,
				ResourceName:       "opnsense_hwprobe_settings.test",
				ImportState:        true,
				ImportStateId:      "hwprobe_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccHwprobeSettingsConfig(true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_hwprobe_settings.test", "enabled", "true"),
					resource.TestCheckResourceAttrPair("data.opnsense_hwprobe_settings.test", "enabled", "opnsense_hwprobe_settings.test", "enabled"),
					resource.TestCheckResourceAttrPair("data.opnsense_hwprobe_settings.test", "id", "opnsense_hwprobe_settings.test", "id"),
				),
			},
			{
				Config: testAccHwprobeSettingsConfig(false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_hwprobe_settings.test", "enabled", "false"),
					resource.TestCheckResourceAttrPair("data.opnsense_hwprobe_settings.test", "enabled", "opnsense_hwprobe_settings.test", "enabled"),
				),
			},
		},
	})
}

func TestAccHwprobeSettingsResource_CreateBlocked(t *testing.T) {
	hwprobePreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_hwprobe_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}

func testAccHwprobeSettingsConfig(enabled bool) string {
	return fmt.Sprintf(`
resource "opnsense_hwprobe_settings" "test" {
  enabled = %t
}

data "opnsense_hwprobe_settings" "test" {
  depends_on = [opnsense_hwprobe_settings.test]
}
`, enabled)
}
