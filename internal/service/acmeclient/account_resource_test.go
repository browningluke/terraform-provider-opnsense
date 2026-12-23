package acmeclient_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Accounts point at the Let's Encrypt staging CA, and nothing registers them.
func TestAccAcmeClientAccountResource(t *testing.T) {
	acmePreCheck(t)

	pair := func(attr string) resource.TestCheckFunc {
		return resource.TestCheckResourceAttrPair("data.opnsense_acmeclient_account.test", attr, "opnsense_acmeclient_account.test", attr)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Every optional attribute omitted.
			{
				Config: `
resource "opnsense_acmeclient_account" "test" {
  name = "tfacc-acme-account"
  ca   = "letsencrypt_test"
}

data "opnsense_acmeclient_account" "test" {
  id = opnsense_acmeclient_account.test.id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_acmeclient_account.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_acmeclient_account.test", "description", ""),
					resource.TestCheckResourceAttr("opnsense_acmeclient_account.test", "email", ""),
					resource.TestCheckResourceAttr("opnsense_acmeclient_account.test", "eab_hmac", ""),
					resource.TestCheckResourceAttr("opnsense_acmeclient_account.test", "key", ""),
					resource.TestCheckResourceAttr("opnsense_acmeclient_account.test", "status_code", "100"),
					pair("name"), pair("ca"), pair("enabled"), pair("status_code"),
				),
			},
			{
				ResourceName:      "opnsense_acmeclient_account.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAccountConfig("tf-acc updated", "custom", "https://acme.example.com/directory", "kid-1", "hmac-1"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_acmeclient_account.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_acmeclient_account.test", "description", "tf-acc updated"),
					resource.TestCheckResourceAttr("opnsense_acmeclient_account.test", "email", "tfacc@example.com"),
					resource.TestCheckResourceAttr("opnsense_acmeclient_account.test", "ca", "custom"),
					resource.TestCheckResourceAttr("opnsense_acmeclient_account.test", "custom_ca", "https://acme.example.com/directory"),
					resource.TestCheckResourceAttr("opnsense_acmeclient_account.test", "eab_kid", "kid-1"),
					resource.TestCheckResourceAttr("opnsense_acmeclient_account.test", "eab_hmac", "hmac-1"),
					resource.TestCheckResourceAttr("opnsense_acmeclient_account.test", "key", "tf-acc-not-a-real-key"),
					pair("eab_hmac"), pair("key"), pair("custom_ca"),
				),
			},
			{
				ResourceName:      "opnsense_acmeclient_account.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Dropping key from the config keeps the stored key.
			{
				Config: `
resource "opnsense_acmeclient_account" "test" {
  name = "tfacc-acme-account"
  ca   = "letsencrypt_test"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_acmeclient_account.test", "key", "tf-acc-not-a-real-key"),
					resource.TestCheckResourceAttr("opnsense_acmeclient_account.test", "eab_hmac", ""),
				),
			},
		},
	})
}

func testAccAccountConfig(description, ca, customCA, kid, hmac string) string {
	return fmt.Sprintf(`
resource "opnsense_acmeclient_account" "test" {
  enabled     = false
  name        = "tfacc-acme-account"
  description = %q
  email       = "tfacc@example.com"
  ca          = %q
  custom_ca   = %q
  eab_kid     = %q
  eab_hmac    = %q
  key         = "tf-acc-not-a-real-key"
}

data "opnsense_acmeclient_account" "test" {
  id = opnsense_acmeclient_account.test.id
}
`, description, ca, customCA, kid, hmac)
}
