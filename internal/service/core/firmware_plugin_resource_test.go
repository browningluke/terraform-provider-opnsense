package core_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/core"
	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// testAccFirmwarePlugin is a small theme with no service, safe to install and remove.
const testAccFirmwarePlugin = "os-theme-cicada"

// testAccFirmwarePluginPreCheck skips unless OPNSENSE_TEST_FIRMWARE_PLUGIN=1:
// installing needs the package mirror and an up-to-date core, which CI's
// image doesn't guarantee.
func testAccFirmwarePluginPreCheck(t *testing.T) {
	acctest.AccPreCheck(t)
	if os.Getenv("OPNSENSE_TEST_FIRMWARE_PLUGIN") != "1" {
		t.Skip("OPNSENSE_TEST_FIRMWARE_PLUGIN=1 required: the test installs and removes " + testAccFirmwarePlugin)
	}
}

func testAccFirmwarePluginInstalled(name string, want bool) func(*terraform.State) error {
	return func(*terraform.State) error {
		c := &core.Controller{Api: api.NewClient(api.Options{
			Uri:           os.Getenv("OPNSENSE_URI"),
			APIKey:        os.Getenv("OPNSENSE_API_KEY"),
			APISecret:     os.Getenv("OPNSENSE_API_SECRET"),
			AllowInsecure: true,
			MaxRetries:    4,
			MinBackoff:    1,
			MaxBackoff:    30,
		})}
		info, err := c.FirmwareInfo(context.Background())
		if err != nil {
			return err
		}
		got := false
		for _, p := range info.Plugin {
			if p.Name == name {
				got = p.Installed == "1"
			}
		}
		if got != want {
			return fmt.Errorf("plugin %s installed = %t, want %t", name, got, want)
		}
		return nil
	}
}

func TestAccFirmwarePluginResource(t *testing.T) {
	const r = "opnsense_firmware_plugin.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccFirmwarePluginPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		// Destroy must uninstall the plugin.
		CheckDestroy: testAccFirmwarePluginInstalled(testAccFirmwarePlugin, false),
		Steps: []resource.TestStep{
			{
				Config: testAccFirmwarePluginConfig(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "name", testAccFirmwarePlugin),
					resource.TestCheckResourceAttr(r, "id", testAccFirmwarePlugin),
					resource.TestCheckResourceAttr(r, "timeout", "600"),
					testAccFirmwarePluginInstalled(testAccFirmwarePlugin, true),
				),
			},
			{
				ResourceName:      r,
				ImportState:       true,
				ImportStateId:     testAccFirmwarePlugin,
				ImportStateVerify: true,
			},
			{
				// A new timeout is an in-place update, not a reinstall.
				Config: testAccFirmwarePluginConfig("timeout = 900"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(r, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "timeout", "900"),
					testAccFirmwarePluginInstalled(testAccFirmwarePlugin, true),
				),
			},
		},
	})
}

// The install job of an unknown package also ends in ***DONE***; create must still fail.
func TestAccFirmwarePluginResource_InstallFails(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccFirmwarePluginPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_firmware_plugin" "test" { name = "os-tf-acc-does-not-exist" }`,
				ExpectError: regexp.MustCompile(`(?s)install\s+job\s+finished\s+but\s+the\s+plugin\s+is\s+not\s+installed.*No\s+packages\s+available`),
			},
		},
	})
}

func testAccFirmwarePluginConfig(extra string) string {
	return fmt.Sprintf(`
resource "opnsense_firmware_plugin" "test" {
  name = %q
  %s
}
`, testAccFirmwarePlugin, extra)
}
