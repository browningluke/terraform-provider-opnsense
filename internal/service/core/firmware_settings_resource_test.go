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
)

// testAccCoreController talks to the test box directly, for setup and cleanup
// the resource under test can't do.
func testAccCoreController() *core.Controller {
	return &core.Controller{Api: api.NewClient(api.Options{
		Uri:           os.Getenv("OPNSENSE_URI"),
		APIKey:        os.Getenv("OPNSENSE_API_KEY"),
		APISecret:     os.Getenv("OPNSENSE_API_SECRET"),
		AllowInsecure: true,
		MaxRetries:    4,
		MinBackoff:    1,
		MaxBackoff:    30,
	})}
}

// The steps change the mirror and reboot setting; the original settings are
// put back afterwards, even when a step fails.
func TestAccFirmwareSettingsResource(t *testing.T) {
	const r, ds = "opnsense_firmware_settings.test", "data.opnsense_firmware_settings.test"
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.AccPreCheck(t)
			c := testAccCoreController()
			orig, err := c.FirmwareGet(context.Background())
			if err != nil {
				t.Fatalf("FirmwareGet: %v", err)
			}
			t.Cleanup(func() {
				if res, err := c.FirmwareSet(context.Background(), &orig.Firmware); err != nil || res.Status != "ok" {
					t.Errorf("restoring firmware settings = %+v, %v", res, err)
				}
			})
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_firmware_settings" "test" {}`,
				ResourceName:       r,
				ImportState:        true,
				ImportStateId:      "firmware_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccFirmwareSettingsConfig(`mirror = "https://pkg.opnsense.org"
  reboot = true`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "mirror", "https://pkg.opnsense.org"),
					resource.TestCheckResourceAttr(r, "reboot", "true"),
					resource.TestCheckResourceAttr(r, "id", "firmware_settings"),
					// Unset attributes keep the firewall's value.
					resource.TestCheckResourceAttrSet(r, "aux"),
					resource.TestCheckResourceAttrPair(ds, "mirror", r, "mirror"),
					resource.TestCheckResourceAttrPair(ds, "flavour", r, "flavour"),
					resource.TestCheckResourceAttrPair(ds, "type", r, "type"),
					resource.TestCheckResourceAttrPair(ds, "subscription", r, "subscription"),
					resource.TestCheckResourceAttrPair(ds, "reboot", r, "reboot"),
					resource.TestCheckResourceAttrPair(ds, "aux", r, "aux"),
					resource.TestCheckResourceAttrPair(ds, "id", r, "id"),
				),
			},
			{
				// OPNsense rejects a subscription for a community mirror; the "failure" status must surface.
				Config:      testAccFirmwareSettingsConfig(`subscription = "not-a-key"`),
				ExpectError: regexp.MustCompile(`(?i)subscription\s+cannot\s+be\s+set`),
			},
			{
				Config: testAccFirmwareSettingsConfig(`mirror = ""
  reboot = false`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "mirror", ""),
					resource.TestCheckResourceAttr(r, "reboot", "false"),
					resource.TestCheckResourceAttrPair(ds, "mirror", r, "mirror"),
				),
			},
		},
	})
}

func TestAccFirmwareSettingsResource_CreateBlocked(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_firmware_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}

func testAccFirmwareSettingsConfig(attrs string) string {
	return fmt.Sprintf(`
resource "opnsense_firmware_settings" "test" {
  %s
}

data "opnsense_firmware_settings" "test" {
  depends_on = [opnsense_firmware_settings.test]
}
`, attrs)
}
