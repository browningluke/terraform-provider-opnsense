package syslog_test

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

// The test VM keeps 31 days of logs; the last step puts that back.
func TestAccSyslogSettingsDataSource(t *testing.T) {
	config := func(body string) string {
		return `
resource "opnsense_syslog_settings" "test" {
  ` + body + `
}

data "opnsense_syslog_settings" "test" {
  depends_on = [opnsense_syslog_settings.test]
}
`
	}
	pairs := dsCovPairs("opnsense_syslog_settings", "enabled", "log_local", "max_file_size", "max_preserve")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_syslog_settings" "test" {}`,
				ResourceName:       "opnsense_syslog_settings.test",
				ImportState:        true,
				ImportStateId:      "syslog_settings",
				ImportStatePersist: true,
			},
			{Config: config(`max_preserve = 20`), Check: pairs},
			{Config: config(`max_preserve = 31`), Check: pairs},
		},
	})
}
