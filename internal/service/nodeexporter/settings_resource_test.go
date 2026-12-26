package nodeexporter_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/nodeexporter"
	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const settingsRes = "opnsense_node_exporter_settings.test"

func nodeExporterPreCheck(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-node_exporter", "/api/nodeexporter/general/get")
}

func testAccController() *nodeexporter.Controller {
	return &nodeexporter.Controller{Api: api.NewClient(api.Options{
		Uri:           os.Getenv("OPNSENSE_URI"),
		APIKey:        os.Getenv("OPNSENSE_API_KEY"),
		APISecret:     os.Getenv("OPNSENSE_API_SECRET"),
		AllowInsecure: true,
		MaxRetries:    4,
		MinBackoff:    1,
		MaxBackoff:    30,
	})}
}

// testAccCheckServiceStatus reads nodeexporter/service/status: "running" proves
// the reconfigure rendered a working rc.conf.d entry, "disabled" that it is off.
func testAccCheckServiceStatus(want string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		var res struct {
			Status string `json:"status"`
		}
		_, err := api.Call(testAccController().Client(), context.Background(),
			api.RPCOpts{BaseEndpoint: "/nodeexporter/service/status", Method: "GET"}, &res)
		if err != nil {
			return err
		}
		if res.Status != want {
			return fmt.Errorf("node_exporter status = %q, want %q", res.Status, want)
		}
		return nil
	}
}

// The steps start the exporter on 127.0.0.1:19100. The original settings are
// put back (and applied) afterwards, even when a step fails, since destroying
// the singleton only removes it from state.
func TestAccNodeExporterSettingsResource(t *testing.T) {
	nodeExporterPreCheck(t)
	c := testAccController()
	ctx := context.Background()
	orig, err := c.GeneralGet(ctx)
	if err != nil {
		t.Fatalf("GeneralGet: %s", err)
	}
	t.Cleanup(func() {
		if _, err := c.GeneralSet(ctx, &orig.General); err != nil {
			t.Errorf("restore settings: %s", err)
		}
		if err := c.Client().ReconfigureService(ctx, "/nodeexporter/service/reconfigure"); err != nil {
			t.Errorf("restore reconfigure: %s", err)
		}
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_node_exporter_settings" "test" {}`,
				ResourceName:       settingsRes,
				ImportState:        true,
				ImportStateId:      "node_exporter_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccNodeExporterSettingsConfig(true, "127.0.0.1", 19100, true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(settingsRes, "enabled", "true"),
					resource.TestCheckResourceAttr(settingsRes, "listen_address", "127.0.0.1"),
					resource.TestCheckResourceAttr(settingsRes, "listen_port", "19100"),
					resource.TestCheckResourceAttr(settingsRes, "collector_ntp", "true"),
					resource.TestCheckResourceAttr(settingsRes, "collector_cpu", "true"),
					testAccNodeExporterDataSourcePair(),
					testAccCheckServiceStatus("running"),
				),
			},
			{
				ResourceName:      settingsRes,
				ImportState:       true,
				ImportStateId:     "node_exporter_settings",
				ImportStateVerify: true,
			},
			{
				Config: testAccNodeExporterSettingsConfig(false, "0.0.0.0", 9100, false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(settingsRes, "enabled", "false"),
					resource.TestCheckResourceAttr(settingsRes, "listen_port", "9100"),
					resource.TestCheckResourceAttr(settingsRes, "collector_ntp", "false"),
					// Unset attributes keep the firewall's value.
					resource.TestCheckResourceAttr(settingsRes, "collector_cpu", "true"),
					testAccNodeExporterDataSourcePair(),
					testAccCheckServiceStatus("disabled"),
				),
			},
		},
	})
}

func TestAccNodeExporterSettingsResource_CreateBlocked(t *testing.T) {
	nodeExporterPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_node_exporter_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}

func testAccNodeExporterDataSourcePair() resource.TestCheckFunc {
	var checks []resource.TestCheckFunc
	for _, a := range []string{"id", "enabled", "listen_address", "listen_port", "collector_cpu", "collector_exec",
		"collector_filesystem", "collector_loadavg", "collector_meminfo", "collector_netdev", "collector_time",
		"collector_devstat", "collector_interrupts", "collector_ntp", "collector_zfs"} {
		checks = append(checks, resource.TestCheckResourceAttrPair("data.opnsense_node_exporter_settings.test", a, settingsRes, a))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}

func testAccNodeExporterSettingsConfig(enabled bool, address string, port int, ntp bool) string {
	cpu := ""
	if enabled {
		cpu = "collector_cpu = true"
	}
	return fmt.Sprintf(`
resource "opnsense_node_exporter_settings" "test" {
  enabled        = %t
  listen_address = %q
  listen_port    = %d
  collector_ntp  = %t
  %s
}

data "opnsense_node_exporter_settings" "test" {
  depends_on = [opnsense_node_exporter_settings.test]
}
`, enabled, address, port, ntp, cpu)
}
