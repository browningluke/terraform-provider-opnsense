package acmeclient_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAcmeClientValidationResource(t *testing.T) {
	acmePreCheck(t)

	const res = "opnsense_acmeclient_validation.test"
	pair := func(attr string) resource.TestCheckFunc {
		return resource.TestCheckResourceAttrPair("data.opnsense_acmeclient_validation.test", attr, res, attr)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "opnsense_acmeclient_validation" "test" {
  name        = "tfacc-acme-validation"
  dns_service = "dns_cf"
  dns_parameters = {
    dns_cf_token      = "tf-acc-token"
    dns_cf_account_id = "tf-acc-account"
  }
}

data "opnsense_acmeclient_validation" "test" {
  id = opnsense_acmeclient_validation.test.id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "enabled", "true"),
					resource.TestCheckResourceAttr(res, "method", "dns01"),
					resource.TestCheckResourceAttr(res, "dns_sleep", "0"),
					resource.TestCheckResourceAttr(res, "http_service", "opnsense"),
					resource.TestCheckResourceAttr(res, "http_opn_autodiscovery", "true"),
					resource.TestCheckResourceAttr(res, "http_opn_ipaddresses.#", "0"),
					resource.TestCheckResourceAttr(res, "dns_parameters.%", "2"),
					resource.TestCheckResourceAttr(res, "dns_parameters.dns_cf_token", "tf-acc-token"),
					resource.TestCheckResourceAttr(res, "dns_parameters.dns_cf_account_id", "tf-acc-account"),
					pair("dns_service"), pair("dns_parameters.%"), pair("dns_parameters.dns_cf_token"), pair("method"),
				),
			},
			{ResourceName: res, ImportState: true, ImportStateVerify: true},
			// A key dropped from dns_parameters is cleared in OPNsense: the read-back
			// map holds every non-empty DNS API field, so a leftover would show here.
			{
				Config: `
resource "opnsense_acmeclient_validation" "test" {
  name        = "tfacc-acme-validation"
  description = "tf-acc updated"
  dns_service = "dns_cf"
  dns_sleep   = 120
  dns_parameters = {
    dns_cf_token   = "tf-acc-token-2"
    dns_cf_zone_id = "tf-acc-zone"
  }
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "description", "tf-acc updated"),
					resource.TestCheckResourceAttr(res, "dns_sleep", "120"),
					resource.TestCheckResourceAttr(res, "dns_parameters.%", "2"),
					resource.TestCheckResourceAttr(res, "dns_parameters.dns_cf_token", "tf-acc-token-2"),
					resource.TestCheckResourceAttr(res, "dns_parameters.dns_cf_zone_id", "tf-acc-zone"),
					resource.TestCheckNoResourceAttr(res, "dns_parameters.dns_cf_account_id"),
				),
			},
			{
				Config: `
resource "opnsense_acmeclient_validation" "test" {
  name                   = "tfacc-acme-validation"
  enabled                = false
  method                 = "http01"
  http_opn_autodiscovery = false
  http_opn_interface     = "wan"
  http_opn_ipaddresses   = ["192.0.2.10", "192.0.2.11"]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "enabled", "false"),
					resource.TestCheckResourceAttr(res, "method", "http01"),
					resource.TestCheckResourceAttr(res, "http_opn_interface", "wan"),
					resource.TestCheckResourceAttr(res, "http_opn_ipaddresses.#", "2"),
					resource.TestCheckResourceAttr(res, "dns_parameters.%", "0"),
				),
			},
			{ResourceName: res, ImportState: true, ImportStateVerify: true},
		},
	})
}

func TestAccAcmeClientValidationResource_UnknownParameter(t *testing.T) {
	acmePreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "opnsense_acmeclient_validation" "test" {
  name           = "tfacc-acme-validation-typo"
  dns_service    = "dns_cf"
  dns_parameters = { dns_cf_tokn = "x" }
}
`,
				ExpectError: regexp.MustCompile(`unknown\s+parameters:\s+dns_cf_tokn`),
			},
		},
	})
}
