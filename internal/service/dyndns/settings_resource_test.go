package dyndns_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/dyndns"
	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

const dyndnsSettingsAttrs = "enabled verbose allow_ipv6 daemon_delay backend id"

// Changes verbose, allow_ipv6 and the interval, leaves enabled alone so no
// daemon starts, and puts the original settings back even when a step fails.
// Skips when os-ddclient is not installed.
func TestAccDyndnsSettingsResource(t *testing.T) {
	const r = "opnsense_dyndns_settings.test"
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PluginPreCheck(t, "os-ddclient", "/api/dyndns/settings/get")
			c := &dyndns.Controller{Api: api.NewClient(api.Options{
				Uri:           os.Getenv("OPNSENSE_URI"),
				APIKey:        os.Getenv("OPNSENSE_API_KEY"),
				APISecret:     os.Getenv("OPNSENSE_API_SECRET"),
				AllowInsecure: true,
				MaxRetries:    4,
				MinBackoff:    1,
				MaxBackoff:    30,
			})}
			orig, err := c.SettingsGet(context.Background())
			if err != nil {
				t.Fatalf("SettingsGet: %v", err)
			}
			t.Cleanup(func() {
				if res, err := c.SettingsUpdate(context.Background(), &orig.Ddclient); err != nil || res.Result != "saved" {
					t.Errorf("restoring dyndns settings = %+v, %v", res, err)
				}
			})
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_dyndns_settings" "test" {}`,
				ResourceName:       r,
				ImportState:        true,
				ImportStateId:      "dyndns_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccDyndnsSettingsConfig(true, true, 4321),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "verbose", "true"),
					resource.TestCheckResourceAttr(r, "allow_ipv6", "true"),
					resource.TestCheckResourceAttr(r, "daemon_delay", "4321"),
					resource.TestCheckResourceAttr(r, "backend", "opnsense"),
					resource.TestCheckResourceAttr(r, "id", "dyndns_settings"),
					testAccDyndnsSettingsDataSourcePair(),
				),
			},
			{
				Config: testAccDyndnsSettingsConfig(false, false, 1234),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "verbose", "false"),
					resource.TestCheckResourceAttr(r, "allow_ipv6", "false"),
					resource.TestCheckResourceAttr(r, "daemon_delay", "1234"),
					testAccDyndnsSettingsDataSourcePair(),
				),
			},
			// Unset attributes keep the firewall's values.
			{
				Config: `resource "opnsense_dyndns_settings" "test" {}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.TestCheckResourceAttr(r, "daemon_delay", "1234"),
			},
		},
	})
}

func TestAccDyndnsSettingsResource_CreateBlocked(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PluginPreCheck(t, "os-ddclient", "/api/dyndns/settings/get") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_dyndns_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}

func testAccDyndnsSettingsDataSourcePair() resource.TestCheckFunc {
	var checks []resource.TestCheckFunc
	for _, a := range strings.Fields(dyndnsSettingsAttrs) {
		checks = append(checks, resource.TestCheckResourceAttrPair("data.opnsense_dyndns_settings.test", a, "opnsense_dyndns_settings.test", a))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}

func testAccDyndnsSettingsConfig(verbose, allowIPv6 bool, delay int) string {
	return fmt.Sprintf(`
resource "opnsense_dyndns_settings" "test" {
  verbose      = %t
  allow_ipv6   = %t
  daemon_delay = %d
  backend      = "opnsense"
}

data "opnsense_dyndns_settings" "test" {
  depends_on = [opnsense_dyndns_settings.test]
}
`, verbose, allowIPv6, delay)
}
