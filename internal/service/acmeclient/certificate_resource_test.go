package acmeclient_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The certificate is only configured, never issued, so no request reaches a CA.
func TestAccAcmeClientCertificateResource(t *testing.T) {
	acmePreCheck(t)

	const res = "opnsense_acmeclient_certificate.test"
	pair := func(attr string) resource.TestCheckFunc {
		return resource.TestCheckResourceAttrPair("data.opnsense_acmeclient_certificate.test", attr, res, attr)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccCertificateConfig(`
  name       = "tfacc-acme.example.com"
  account    = opnsense_acmeclient_account.test.id
  validation = opnsense_acmeclient_validation.test.id
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "enabled", "true"),
					resource.TestCheckResourceAttr(res, "alt_names.#", "0"),
					resource.TestCheckResourceAttr(res, "actions.#", "0"),
					resource.TestCheckResourceAttr(res, "key_length", "key_4096"),
					resource.TestCheckResourceAttr(res, "ocsp", "false"),
					resource.TestCheckResourceAttr(res, "auto_renewal", "true"),
					resource.TestCheckResourceAttr(res, "renew_interval", "60"),
					resource.TestCheckResourceAttr(res, "alias_mode", "none"),
					resource.TestCheckResourceAttr(res, "cert_ref_id", ""),
					resource.TestCheckResourceAttr(res, "last_update", "-1"),
					resource.TestCheckResourceAttr(res, "status_code", "100"),
					resource.TestCheckResourceAttrPair(res, "account", "opnsense_acmeclient_account.test", "id"),
					resource.TestCheckResourceAttrPair(res, "validation", "opnsense_acmeclient_validation.test", "id"),
					pair("name"), pair("account"), pair("validation"), pair("status_code"),
				),
			},
			{ResourceName: res, ImportState: true, ImportStateVerify: true},
			// Automations run in list order, so the order must survive a round trip.
			{
				Config: testAccCertificateConfig(`
  name           = "tfacc-acme.example.com"
  description    = "tf-acc updated"
  alt_names      = ["a.tfacc-acme.example.com", "b.tfacc-acme.example.com"]
  account        = opnsense_acmeclient_account.test.id
  validation     = opnsense_acmeclient_validation.test.id
  key_length     = "key_ec256"
  ocsp           = true
  profile        = "shortlived"
  actions        = [opnsense_acmeclient_action.second.id, opnsense_acmeclient_action.first.id]
  auto_renewal   = false
  renew_interval = 30
  alias_mode     = "domain"
  domain_alias   = "alias.example.com"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "alt_names.#", "2"),
					resource.TestCheckResourceAttr(res, "key_length", "key_ec256"),
					resource.TestCheckResourceAttr(res, "ocsp", "true"),
					resource.TestCheckResourceAttr(res, "profile", "shortlived"),
					resource.TestCheckResourceAttrPair(res, "actions.0", "opnsense_acmeclient_action.second", "id"),
					resource.TestCheckResourceAttrPair(res, "actions.1", "opnsense_acmeclient_action.first", "id"),
					resource.TestCheckResourceAttr(res, "auto_renewal", "false"),
					resource.TestCheckResourceAttr(res, "renew_interval", "30"),
					resource.TestCheckResourceAttr(res, "alias_mode", "domain"),
					resource.TestCheckResourceAttr(res, "domain_alias", "alias.example.com"),
					pair("actions.0"), pair("actions.1"), pair("alt_names.#"),
				),
			},
			{ResourceName: res, ImportState: true, ImportStateVerify: true},
			{
				Config: testAccCertificateConfig(`
  name       = "tfacc-acme.example.com"
  account    = opnsense_acmeclient_account.test.id
  validation = opnsense_acmeclient_validation.test.id
  actions    = [opnsense_acmeclient_action.first.id, opnsense_acmeclient_action.second.id]
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(res, "actions.0", "opnsense_acmeclient_action.first", "id"),
					resource.TestCheckResourceAttr(res, "alt_names.#", "0"),
					resource.TestCheckResourceAttr(res, "domain_alias", ""),
				),
			},
		},
	})
}

func TestAccAcmeClientDataSources_NotFound(t *testing.T) {
	acmePreCheck(t)

	for _, typ := range []string{
		"opnsense_acmeclient_account", "opnsense_acmeclient_validation", "opnsense_acmeclient_action", "opnsense_acmeclient_certificate",
	} {
		t.Run(typ, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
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

func testAccCertificateConfig(cert string) string {
	return fmt.Sprintf(`
resource "opnsense_acmeclient_account" "test" {
  name = "tfacc-acme-cert"
  ca   = "letsencrypt_test"
}

resource "opnsense_acmeclient_validation" "test" {
  name           = "tfacc-acme-cert"
  dns_service    = "dns_cf"
  dns_parameters = { dns_cf_token = "tf-acc-token" }
}

resource "opnsense_acmeclient_action" "first" {
  name = "tfacc-acme-cert-first"
  type = "configd_restart_gui"
}

resource "opnsense_acmeclient_action" "second" {
  name       = "tfacc-acme-cert-second"
  type       = "configd_generic"
  parameters = { configd_generic_command = "webgui restart" }
}

resource "opnsense_acmeclient_certificate" "test" {%s}

data "opnsense_acmeclient_certificate" "test" {
  id = opnsense_acmeclient_certificate.test.id
}
`, cert)
}
