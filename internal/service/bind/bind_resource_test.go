package bind_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccBindAclResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PluginPreCheck(t, "os-bind", "/api/bind/general/get") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBindAclConfig("tf_acc_acl", `["192.168.50.0/24"]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_bind_acl.test", "name", "tf_acc_acl"),
					resource.TestCheckResourceAttr("opnsense_bind_acl.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_bind_acl.test", "networks.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_bind_acl.test", "networks.*", "192.168.50.0/24"),
					resource.TestCheckResourceAttrSet("opnsense_bind_acl.test", "id"),
				),
			},
			{
				ResourceName:      "opnsense_bind_acl.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccBindAclConfig("tf_acc_acl2", `["192.168.50.0/24", "10.10.0.0/16"]`) + `
data "opnsense_bind_acl" "test" {
  id = opnsense_bind_acl.test.id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_bind_acl.test", "name", "tf_acc_acl2"),
					resource.TestCheckResourceAttr("opnsense_bind_acl.test", "networks.#", "2"),
					resource.TestCheckResourceAttr("data.opnsense_bind_acl.test", "name", "tf_acc_acl2"),
					resource.TestCheckResourceAttr("data.opnsense_bind_acl.test", "networks.#", "2"),
				),
			},
		},
	})
}

func TestAccBindDomainAndRecordResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PluginPreCheck(t, "os-bind", "/api/bind/general/get") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBindDomainConfig("tf-acc.example.com", 86400, "192.168.50.10"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "domain_name", "tf-acc.example.com"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "allow_rndc_update", "true"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "ttl", "86400"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "allow_query.#", "1"),
					resource.TestCheckResourceAttrPair("opnsense_bind_domain.test", "allow_query.0", "opnsense_bind_acl.test", "id"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "dns_server", "ns.tf-acc.example.com"),
					resource.TestCheckResourceAttrPair("opnsense_bind_record.test", "domain", "opnsense_bind_domain.test", "id"),
					resource.TestCheckResourceAttr("opnsense_bind_record.test", "name", "www"),
					resource.TestCheckResourceAttr("opnsense_bind_record.test", "type", "A"),
					resource.TestCheckResourceAttr("opnsense_bind_record.test", "value", "192.168.50.10"),
				),
			},
			{
				ResourceName:      "opnsense_bind_domain.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      "opnsense_bind_record.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccBindDomainConfig("tf-acc.example.com", 3600, "192.168.50.20") + `
data "opnsense_bind_domain" "test" {
  id         = opnsense_bind_domain.test.id
  depends_on = [opnsense_bind_record.test]
}

data "opnsense_bind_record" "test" {
  id = opnsense_bind_record.test.id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "ttl", "3600"),
					resource.TestCheckResourceAttr("opnsense_bind_record.test", "value", "192.168.50.20"),
					resource.TestCheckResourceAttr("data.opnsense_bind_domain.test", "type", "primary"),
					resource.TestCheckResourceAttr("data.opnsense_bind_domain.test", "ttl", "3600"),
					resource.TestCheckResourceAttrSet("data.opnsense_bind_domain.test", "serial"),
					resource.TestCheckResourceAttr("data.opnsense_bind_record.test", "value", "192.168.50.20"),
				),
			},
		},
	})
}

func testAccBindAclConfig(name, networks string) string {
	return fmt.Sprintf(`
resource "opnsense_bind_acl" "test" {
  name     = %q
  networks = %s
}
`, name, networks)
}

func testAccBindDomainConfig(zone string, ttl int, address string) string {
	return fmt.Sprintf(`
resource "opnsense_bind_acl" "test" {
  name     = "tf_acc_domain_acl"
  networks = ["192.168.50.0/24"]
}

resource "opnsense_bind_domain" "test" {
  domain_name = %[1]q
  allow_query = [opnsense_bind_acl.test.id]
  ttl         = %[2]d
  mail_admin  = "hostmaster.%[1]s"
  dns_server  = "ns.%[1]s"
}

resource "opnsense_bind_record" "test" {
  domain = opnsense_bind_domain.test.id
  name   = "www"
  type   = "A"
  value  = %[3]q
}
`, zone, ttl, address)
}
