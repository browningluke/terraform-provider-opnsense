package monit_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccMonitResources(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccMonitConfig("75", "alert", `["resource", "status"]`, "every 2 cycles", "10"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_monit_test.cpu", "condition", "cpu is greater than 75% for 3 cycles"),
					resource.TestCheckResourceAttr("opnsense_monit_test.cpu", "type", "ProcessResource"),
					resource.TestCheckResourceAttr("opnsense_monit_test.cpu", "action", "alert"),
					resource.TestCheckResourceAttr("opnsense_monit_service.unbound", "type", "process"),
					resource.TestCheckResourceAttr("opnsense_monit_service.unbound", "tests.#", "1"),
					resource.TestCheckResourceAttrPair("opnsense_monit_service.unbound", "tests.0", "opnsense_monit_test.cpu", "id"),
					resource.TestCheckResourceAttr("opnsense_monit_service.unbound", "poll_time", "every 2 cycles"),
					resource.TestCheckResourceAttr("opnsense_monit_alert.ops", "events.#", "2"),
					resource.TestCheckResourceAttr("opnsense_monit_alert.ops", "reminder", "10"),
					resource.TestCheckResourceAttr("opnsense_monit_service.unbound", "timeout", "300"),
					resource.TestCheckResourceAttrPair("data.opnsense_monit_service.unbound", "start_timeout", "opnsense_monit_service.unbound", "start_timeout"),
					resource.TestCheckResourceAttrPair("data.opnsense_monit_alert.ops", "reminder", "opnsense_monit_alert.ops", "reminder"),
					resource.TestCheckResourceAttr("data.opnsense_monit_service.unbound", "pidfile", "/var/run/unbound.pid"),
					resource.TestCheckResourceAttr("data.opnsense_monit_test.cpu", "action", "alert"),
					resource.TestCheckResourceAttr("data.opnsense_monit_alert.ops", "recipient", "ops@example.com"),
				),
			},
			{ResourceName: "opnsense_monit_test.cpu", ImportState: true, ImportStateVerify: true},
			{ResourceName: "opnsense_monit_service.unbound", ImportState: true, ImportStateVerify: true},
			{ResourceName: "opnsense_monit_alert.ops", ImportState: true, ImportStateVerify: true},
			{
				Config: testAccMonitConfig("90", "restart", `[]`, "", "null"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_monit_test.cpu", "condition", "cpu is greater than 90% for 3 cycles"),
					resource.TestCheckResourceAttr("opnsense_monit_test.cpu", "action", "restart"),
					resource.TestCheckResourceAttr("opnsense_monit_service.unbound", "poll_time", ""),
					resource.TestCheckResourceAttr("opnsense_monit_alert.ops", "events.#", "0"),
					resource.TestCheckNoResourceAttr("opnsense_monit_alert.ops", "reminder"),
				),
			},
		},
	})
}

func testAccMonitConfig(cpu, action, events, poll, reminder string) string {
	return fmt.Sprintf(`
resource "opnsense_monit_test" "cpu" {
  name      = "tf-acc-cpu"
  condition = "cpu is greater than %[1]s%% for 3 cycles"
  action    = %[2]q
}

resource "opnsense_monit_service" "unbound" {
  enabled   = false
  name      = "tf_acc_unbound"
  type      = "process"
  pidfile   = "/var/run/unbound.pid"
  start     = "/usr/local/sbin/configctl unbound start"
  stop      = "/usr/local/sbin/configctl unbound stop"
  tests     = [opnsense_monit_test.cpu.id]
  poll_time = %[4]q
}

resource "opnsense_monit_alert" "ops" {
  enabled   = false
  recipient = "ops@example.com"
  events    = %[3]s
  reminder  = %[5]s
}

data "opnsense_monit_service" "unbound" {
  id = opnsense_monit_service.unbound.id
}

data "opnsense_monit_test" "cpu" {
  id = opnsense_monit_test.cpu.id
}

data "opnsense_monit_alert" "ops" {
  id = opnsense_monit_alert.ops.id
}
`, cpu, action, events, poll, reminder)
}

func TestAccMonitDataSources_NotFound(t *testing.T) {
	for _, typ := range []string{"opnsense_monit_service", "opnsense_monit_test", "opnsense_monit_alert"} {
		t.Run(typ, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { acctest.AccPreCheck(t) },
				ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						Config:      `data "` + typ + `" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
						ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
					},
				},
			})
		})
	}
}
