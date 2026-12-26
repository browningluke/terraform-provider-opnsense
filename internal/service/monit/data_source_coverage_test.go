package monit_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// dsCovPairs pairs id, attrs and every attribute in the data source's state
// (which covers set elements) with the resource.
func dsCovPairs(typ string, attrs ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		d := "data." + typ + ".test"
		ds, ok := s.RootModule().Resources[d]
		if !ok {
			return fmt.Errorf("%s not found in state", d)
		}
		keys := append([]string{"id"}, attrs...)
		for k := range ds.Primary.Attributes {
			if k != "%" {
				keys = append(keys, k)
			}
		}
		var checks []resource.TestCheckFunc
		for _, k := range keys {
			checks = append(checks, resource.TestCheckResourceAttrPair(d, k, typ+".test", k))
		}
		return resource.ComposeAggregateTestCheckFunc(checks...)(s)
	}
}

// The test VM has Monit disabled, polling every 120s and mailing via
// 127.0.0.1:25; the last step puts that back.
func TestAccMonitSettingsDataSource(t *testing.T) {
	config := func(body string) string {
		return `
resource "opnsense_monit_settings" "test" {
  ` + body + `
}

data "opnsense_monit_settings" "test" {
  depends_on = [opnsense_monit_settings.test]
}
`
	}
	pairs := dsCovPairs("opnsense_monit_settings", "enabled", "event_queue_path", "event_queue_slots", "httpd_allow.#", "httpd_enabled", "httpd_port", "httpd_username", "interval", "log_file", "mail_port", "mail_servers.#", "mail_ssl", "mail_ssl_verify", "mail_ssl_version", "mail_username", "mmonit_register_credentials", "mmonit_timeout", "mmonit_url", "start_delay", "state_file")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_monit_settings" "test" {}`,
				ResourceName:       "opnsense_monit_settings.test",
				ImportState:        true,
				ImportStateId:      "monit_settings",
				ImportStatePersist: true,
			},
			{Config: config(`interval     = 90
  mail_servers = ["192.0.2.25", "192.0.2.26"]
  mail_port    = 587`), Check: pairs},
			{Config: config(`interval     = 120
  mail_servers = ["127.0.0.1"]
  mail_port    = 25`), Check: pairs},
		},
	})
}
