package bind_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccBindRecordResource(t *testing.T) {
	bindPreCheck(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Every optional attribute omitted.
			{
				Config: testAccBindRecordConfig(`
  value  = "192.0.2.10"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair("opnsense_bind_record.test", "domain", "opnsense_bind_domain.test", "id"),
					resource.TestCheckResourceAttr("opnsense_bind_record.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_bind_record.test", "name", ""),
					resource.TestCheckResourceAttr("opnsense_bind_record.test", "type", "A"),
					resource.TestCheckResourceAttr("opnsense_bind_record.test", "value", "192.0.2.10"),
					testAccCheckPair("opnsense_bind_record", "id", "enabled", "domain", "name", "type", "value"),
				),
			},
			{
				ResourceName:      "opnsense_bind_record.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccBindRecordConfig(`
  enabled = false
  name    = "mail"
  type    = "MX"
  value   = "10 mx.example.com."`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_bind_record.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_bind_record.test", "name", "mail"),
					resource.TestCheckResourceAttr("opnsense_bind_record.test", "type", "MX"),
					resource.TestCheckResourceAttr("opnsense_bind_record.test", "value", "10 mx.example.com."),
					testAccCheckPair("opnsense_bind_record", "enabled", "domain", "name", "type", "value"),
				),
			},
		},
	})
}

func testAccBindRecordConfig(body string) string {
	return fmt.Sprintf(`
resource "opnsense_bind_domain" "test" {
  domain_name = "tf-acc-record.example"
}

resource "opnsense_bind_record" "test" {
  domain = opnsense_bind_domain.test.id%s
}

data "opnsense_bind_record" "test" {
  id = opnsense_bind_record.test.id
}
`, body)
}
