package bind_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

var domainAttrs = []string{
	"id", "enabled", "domain_name", "allow_transfer.#", "allow_rndc_transfer", "allow_query.#", "allow_rndc_update",
	"ttl", "refresh", "retry", "expire", "negative", "mail_admin", "dns_server",
}

func TestAccBindDomainResource(t *testing.T) {
	bindPreCheck(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Every optional attribute omitted: the defaults must match what OPNsense stores.
			{
				Config: testAccBindDomainConfig(`
  domain_name = "tf-acc.example"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "domain_name", "tf-acc.example"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "allow_transfer.#", "0"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "allow_rndc_transfer", "false"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "allow_query.#", "0"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "allow_rndc_update", "true"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "ttl", "86400"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "refresh", "21600"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "retry", "3600"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "expire", "3542400"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "negative", "3600"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "mail_admin", "mail.opnsense.localdomain"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "dns_server", "opnsense.localdomain"),
					testAccCheckPair("opnsense_bind_domain", domainAttrs...),
				),
			},
			{
				ResourceName:      "opnsense_bind_domain.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccBindDomainConfig(`
  domain_name         = "2.0.192.in-addr.arpa"
  enabled             = false
  allow_transfer      = [opnsense_bind_acl.test.id]
  allow_rndc_transfer = true
  allow_query         = [opnsense_bind_acl.test.id]
  allow_rndc_update   = false
  ttl                 = 3600
  refresh             = 7200
  retry               = 600
  expire              = 1209600
  negative            = 300
  mail_admin          = "hostmaster@example.com"
  dns_server          = "ns1.example.com"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "domain_name", "2.0.192.in-addr.arpa"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "enabled", "false"),
					resource.TestCheckResourceAttrPair("opnsense_bind_domain.test", "allow_transfer.0", "opnsense_bind_acl.test", "id"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "allow_rndc_transfer", "true"),
					resource.TestCheckResourceAttrPair("opnsense_bind_domain.test", "allow_query.0", "opnsense_bind_acl.test", "id"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "allow_rndc_update", "false"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "ttl", "3600"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "refresh", "7200"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "retry", "600"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "expire", "1209600"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "negative", "300"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "mail_admin", "hostmaster@example.com"),
					resource.TestCheckResourceAttr("opnsense_bind_domain.test", "dns_server", "ns1.example.com"),
					testAccCheckPair("opnsense_bind_domain", append(domainAttrs, "allow_query.0", "allow_transfer.0")...),
				),
			},
		},
	})
}

func testAccBindDomainConfig(body string) string {
	return fmt.Sprintf(`
resource "opnsense_bind_acl" "test" {
  name     = "tf_acc_domain"
  networks = ["192.0.2.0/24"]
}

resource "opnsense_bind_domain" "test" {%s
}

data "opnsense_bind_domain" "test" {
  id = opnsense_bind_domain.test.id
}
`, body)
}
