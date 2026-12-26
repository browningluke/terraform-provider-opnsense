package kea_test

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

// The test VM's agent is disabled on 127.0.0.1:8000; the last step puts that back.
func TestAccKeaCtrlAgentDataSource(t *testing.T) {
	config := func(body string) string {
		return `
resource "opnsense_kea_control_agent" "test" {
  ` + body + `
}

data "opnsense_kea_control_agent" "test" {
  depends_on = [opnsense_kea_control_agent.test]
}
`
	}
	pairs := dsCovPairs("opnsense_kea_control_agent", "enabled", "http_host", "http_port")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_kea_control_agent" "test" {}`,
				ResourceName:       "opnsense_kea_control_agent.test",
				ImportState:        true,
				ImportStateId:      "kea_control_agent",
				ImportStatePersist: true,
			},
			{Config: config(`http_port = 8001`), Check: pairs},
			{Config: config(`http_port = 8000`), Check: pairs},
		},
	})
}
