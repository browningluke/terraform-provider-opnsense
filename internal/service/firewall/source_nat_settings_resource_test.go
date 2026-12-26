package firewall_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/firewall"
	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Switches to manual mode and back to automatic, checking the loaded pf NAT
// rules each time. The VM's original mode is put back (and applied) even when
// a step fails.
func TestAccFirewallSourceNatSettingsResource(t *testing.T) {
	const r = "opnsense_firewall_source_nat_settings.test"
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.AccPreCheck(t)
			c := &firewall.Controller{Api: api.NewClient(api.Options{
				Uri:           os.Getenv("OPNSENSE_URI"),
				APIKey:        os.Getenv("OPNSENSE_API_KEY"),
				APISecret:     os.Getenv("OPNSENSE_API_SECRET"),
				AllowInsecure: true,
				MaxRetries:    4,
				MinBackoff:    1,
				MaxBackoff:    30,
			})}
			orig, err := c.SourceNatGet(context.Background())
			if err != nil {
				t.Fatalf("SourceNatGet: %v", err)
			}
			t.Cleanup(func() {
				if res, err := c.SourceNatUpdate(context.Background(), &orig.Filter); err != nil || res.Result != "saved" {
					t.Errorf("restoring the source NAT mode = %+v, %v", res, err)
				}
				if err := c.Client().ReconfigureService(context.Background(), "/firewall/source_nat/apply"); err != nil {
					t.Errorf("applying the restored source NAT mode: %v", err)
				}
			})
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_firewall_source_nat_settings" "test" {}`,
				ResourceName:       r,
				ImportState:        true,
				ImportStateId:      "firewall_source_nat_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccSourceNatSettingsConfig("advanced"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "mode", "advanced"),
					resource.TestCheckResourceAttr(r, "id", "firewall_source_nat_settings"),
					resource.TestCheckResourceAttrPair("data.opnsense_firewall_source_nat_settings.test", "mode", r, "mode"),
					resource.TestCheckResourceAttrPair("data.opnsense_firewall_source_nat_settings.test", "id", r, "id"),
					testAccCheckAutomaticSourceNat(false),
				),
			},
			{
				Config: testAccSourceNatSettingsConfig("automatic"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "mode", "automatic"),
					resource.TestCheckResourceAttrPair("data.opnsense_firewall_source_nat_settings.test", "mode", r, "mode"),
					testAccCheckAutomaticSourceNat(true),
				),
			},
			// Unset keeps the firewall's mode.
			{
				Config: `resource "opnsense_firewall_source_nat_settings" "test" {}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.TestCheckResourceAttr(r, "mode", "automatic"),
			},
		},
	})
}

func TestAccFirewallSourceNatSettingsResource_CreateBlocked(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_firewall_source_nat_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}

// testAccCheckAutomaticSourceNat checks whether pf has the automatic outbound
// NAT rules loaded; only those translate ISAKMP (port 500) with a static port.
func testAccCheckAutomaticSourceNat(want bool) resource.TestCheckFunc {
	return func(*terraform.State) error {
		rules, err := testAccLoadedPfRules("nat rules")
		if err != nil {
			return err
		}
		got := false
		for _, rule := range rules {
			got = got || strings.Contains(rule, "port = isakmp")
		}
		if got != want {
			return fmt.Errorf("automatic source NAT rules loaded = %t, want %t: %q", got, want, rules)
		}
		return nil
	}
}

func testAccSourceNatSettingsConfig(mode string) string {
	return fmt.Sprintf(`
resource "opnsense_firewall_source_nat_settings" "test" {
  mode = %q
}

data "opnsense_firewall_source_nat_settings" "test" {
  depends_on = [opnsense_firewall_source_nat_settings.test]
}
`, mode)
}
