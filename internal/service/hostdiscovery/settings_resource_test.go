package hostdiscovery_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/hostdiscovery"
	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const settingsRes = "opnsense_hostdiscovery_settings.test"

func testAccController() *hostdiscovery.Controller {
	return &hostdiscovery.Controller{Api: api.NewClient(api.Options{
		Uri:           os.Getenv("OPNSENSE_URI"),
		APIKey:        os.Getenv("OPNSENSE_API_KEY"),
		APISecret:     os.Getenv("OPNSENSE_API_SECRET"),
		AllowInsecure: true,
		MaxRetries:    4,
		MinBackoff:    1,
		MaxBackoff:    30,
	})}
}

// testAccCheckServiceStatus reads hostdiscovery/service/status, which proves
// the reconfigure left hostwatch running with the new settings.
func testAccCheckServiceStatus(want string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		var res struct {
			Status string `json:"status"`
		}
		_, err := api.Call(testAccController().Client(), context.Background(),
			api.RPCOpts{BaseEndpoint: "/hostdiscovery/service/status", Method: "GET"}, &res)
		if err != nil {
			return err
		}
		if res.Status != want {
			return fmt.Errorf("hostwatch status = %q, want %q", res.Status, want)
		}
		return nil
	}
}

// The original settings are put back (and applied) afterwards, even when a
// step fails, since destroying the singleton only removes it from state.
func TestAccHostdiscoverySettingsResource(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.AccPreCheck(t)
	c := testAccController()
	ctx := context.Background()
	orig, err := c.SettingsGet(ctx)
	if err != nil {
		t.Fatalf("SettingsGet: %s", err)
	}
	t.Cleanup(func() {
		if _, err := c.SettingsSet(ctx, &orig.Hostdiscovery); err != nil {
			t.Errorf("restore settings: %s", err)
		}
		if err := c.Client().ReconfigureService(ctx, "/hostdiscovery/service/reconfigure"); err != nil {
			t.Errorf("restore reconfigure: %s", err)
		}
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_hostdiscovery_settings" "test" {}`,
				ResourceName:       settingsRes,
				ImportState:        true,
				ImportStateId:      "hostdiscovery_settings",
				ImportStatePersist: true,
			},
			{
				Config: `
resource "opnsense_hostdiscovery_settings" "test" {
  enabled              = true
  verbose              = true
  expire_ipv4_interval = 7200
  expire_ipv6_interval = 3600
  skip_networks        = ["192.0.2.0/24"]
  interfaces           = ["wan"]
}

data "opnsense_hostdiscovery_settings" "test" {
  depends_on = [opnsense_hostdiscovery_settings.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(settingsRes, "verbose", "true"),
					resource.TestCheckResourceAttr(settingsRes, "expire_ipv4_interval", "7200"),
					resource.TestCheckResourceAttr(settingsRes, "expire_ipv6_interval", "3600"),
					resource.TestCheckTypeSetElemAttr(settingsRes, "skip_networks.*", "192.0.2.0/24"),
					resource.TestCheckTypeSetElemAttr(settingsRes, "interfaces.*", "wan"),
					testAccHostdiscoveryDataSourcePair(),
					testAccCheckServiceStatus("running"),
				),
			},
			{
				ResourceName:      settingsRes,
				ImportState:       true,
				ImportStateId:     "hostdiscovery_settings",
				ImportStateVerify: true,
			},
			// The opnsense-iac configuration: every attribute set to OPNsense's default.
			{
				Config: `
resource "opnsense_hostdiscovery_settings" "test" {
  enabled              = true
  expire_ipv4_interval = -1
  expire_ipv6_interval = -1
  interfaces           = []
  promiscuous          = false
  skip_networks        = []
  verbose              = false
}

data "opnsense_hostdiscovery_settings" "test" {
  depends_on = [opnsense_hostdiscovery_settings.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(settingsRes, "verbose", "false"),
					resource.TestCheckResourceAttr(settingsRes, "expire_ipv4_interval", "-1"),
					resource.TestCheckResourceAttr(settingsRes, "skip_networks.#", "0"),
					resource.TestCheckResourceAttr(settingsRes, "interfaces.#", "0"),
					testAccHostdiscoveryDataSourcePair(),
					testAccCheckServiceStatus("running"),
				),
			},
			// Unset attributes keep the firewall's value.
			{
				Config:   `resource "opnsense_hostdiscovery_settings" "test" {}`,
				PlanOnly: true,
			},
		},
	})
}

func TestAccHostdiscoverySettingsResource_CreateBlocked(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_hostdiscovery_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}

func testAccHostdiscoveryDataSourcePair() resource.TestCheckFunc {
	var checks []resource.TestCheckFunc
	for _, a := range []string{"id", "enabled", "promiscuous", "verbose", "skip_networks.#", "expire_ipv4_interval",
		"expire_ipv6_interval", "interfaces.#"} {
		checks = append(checks, resource.TestCheckResourceAttrPair("data.opnsense_hostdiscovery_settings.test", a, settingsRes, a))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}
