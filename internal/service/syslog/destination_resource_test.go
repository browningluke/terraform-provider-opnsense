package syslog_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccSyslogDestinationResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccSyslogDestinationConfig("udp4", "514", `["err", "crit"]`, `["filterlog"]`, false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_syslog_destination.test", "transport", "udp4"),
					resource.TestCheckResourceAttr("opnsense_syslog_destination.test", "hostname", "192.0.2.50"),
					resource.TestCheckResourceAttr("opnsense_syslog_destination.test", "levels.#", "2"),
					resource.TestCheckTypeSetElemAttr("opnsense_syslog_destination.test", "levels.*", "crit"),
					resource.TestCheckResourceAttr("opnsense_syslog_destination.test", "programs.#", "1"),
					resource.TestCheckResourceAttr("opnsense_syslog_destination.test", "facilities.#", "0"),
					resource.TestCheckResourceAttr("opnsense_syslog_destination.test", "rfc5424", "false"),
					resource.TestCheckResourceAttr("opnsense_syslog_destination.test", "port", "514"),
					resource.TestCheckResourceAttrPair("data.opnsense_syslog_destination.test", "port", "opnsense_syslog_destination.test", "port"),
					resource.TestCheckResourceAttr("data.opnsense_syslog_destination.test", "levels.#", "2"),
				),
			},
			{
				ResourceName:      "opnsense_syslog_destination.test",
				ImportState:       true,
				ImportStateVerify: true,
				// suppress is unmanaged when unset; import reads whatever the box has.
				ImportStateVerifyIgnore: []string{"suppress"},
			},
			{
				Config: testAccSyslogDestinationConfig("tcp4", "1514", `[]`, `[]`, true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_syslog_destination.test", "transport", "tcp4"),
					resource.TestCheckResourceAttr("opnsense_syslog_destination.test", "port", "1514"),
					resource.TestCheckResourceAttr("opnsense_syslog_destination.test", "levels.#", "0"),
					resource.TestCheckResourceAttr("opnsense_syslog_destination.test", "rfc5424", "true"),
					resource.TestCheckNoResourceAttr("opnsense_syslog_destination.test", "suppress"),
				),
			},
		},
	})
}

func testAccSyslogDestinationConfig(transport, port, levels, programs string, rfc bool) string {
	return fmt.Sprintf(`
resource "opnsense_syslog_destination" "test" {
  enabled     = false
  transport   = %[1]q
  hostname    = "192.0.2.50"
  port        = %[2]s
  levels      = %[3]s
  programs    = %[4]s
  rfc5424     = %[5]t
  description = "tf acc"
}

data "opnsense_syslog_destination" "test" {
  id = opnsense_syslog_destination.test.id
}
`, transport, port, levels, programs, rfc)
}

// A missing destination is an error for the data source, not an empty result.
func TestAccSyslogDestinationDataSource_NotFound(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
data "opnsense_syslog_destination" "test" {
  id = "00000000-0000-0000-0000-000000000000"
}
`,
				ExpectError: regexp.MustCompile(`(?i)unable to read|not found`),
			},
		},
	})
}
