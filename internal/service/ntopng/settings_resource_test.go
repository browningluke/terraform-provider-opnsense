package ntopng_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func ntopngPreCheck(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-ntopng", "/api/ntopng/general/get")
}

// The test VM has ntopng disabled with the plugin's defaults (HTTP on 3000,
// no HTTPS, no interfaces, no DNS mode); the last step puts those back.
// ntopng stays disabled, so it never starts.
func TestAccNtopngSettingsResource(t *testing.T) {
	ntopngPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_ntopng_settings" "test" {}`,
				ResourceName:       "opnsense_ntopng_settings.test",
				ImportState:        true,
				ImportStateId:      "ntopng_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccNtopngSettingsConfig(`["wan"]`, 3002, 3003, "opnsense_trust_cert.test.ref_id", 0),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_ntopng_settings.test", "interfaces.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_ntopng_settings.test", "interfaces.*", "wan"),
					resource.TestCheckResourceAttr("opnsense_ntopng_settings.test", "http_port", "3002"),
					resource.TestCheckResourceAttr("opnsense_ntopng_settings.test", "https_port", "3003"),
					resource.TestCheckResourceAttrPair("opnsense_ntopng_settings.test", "certificate", "opnsense_trust_cert.test", "ref_id"),
					resource.TestCheckResourceAttr("opnsense_ntopng_settings.test", "dns_mode", "0"),
					// Unset attributes keep the firewall's value.
					resource.TestCheckResourceAttr("opnsense_ntopng_settings.test", "enabled", "false"),
					testAccNtopngSettingsDataSourcePair(),
				),
			},
			{
				Config: testAccNtopngSettingsConfig(`[]`, 3000, -1, `""`, -1),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_ntopng_settings.test", "interfaces.#", "0"),
					resource.TestCheckResourceAttr("opnsense_ntopng_settings.test", "http_port", "3000"),
					resource.TestCheckResourceAttr("opnsense_ntopng_settings.test", "https_port", "-1"),
					resource.TestCheckResourceAttr("opnsense_ntopng_settings.test", "certificate", ""),
					resource.TestCheckResourceAttr("opnsense_ntopng_settings.test", "dns_mode", "-1"),
					testAccNtopngSettingsDataSourcePair(),
				),
			},
		},
	})
}

func TestAccNtopngSettingsResource_CreateBlocked(t *testing.T) {
	ntopngPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_ntopng_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}

func testAccNtopngSettingsDataSourcePair() resource.TestCheckFunc {
	var checks []resource.TestCheckFunc
	for _, a := range []string{"enabled", "interfaces.#", "http_port", "https_port", "certificate", "dns_mode", "id"} {
		checks = append(checks, resource.TestCheckResourceAttrPair("data.opnsense_ntopng_settings.test", a, "opnsense_ntopng_settings.test", a))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}

// The certificate stays in every step so the last step can clear the
// reference before the destroy deletes it.
func testAccNtopngSettingsConfig(interfaces string, httpPort, httpsPort int, cert string, dnsMode int) string {
	return fmt.Sprintf(`
resource "opnsense_trust_ca" "test" {
  description = "tf-acc-ntopng-ca"
  action      = "internal"
  key_type    = "2048"
  digest      = "sha256"
  lifetime    = "3650"
  country     = "US"
  common_name = "tf-acc-ntopng-ca.example.com"
}

resource "opnsense_trust_cert" "test" {
  description = "tf-acc-ntopng"
  action      = "internal"
  caref       = opnsense_trust_ca.test.ref_id
  key_type    = "2048"
  digest      = "sha256"
  cert_type   = "server_cert"
  lifetime    = "397"
  country     = "US"
  common_name = "tf-acc-ntopng.example.com"
}

resource "opnsense_ntopng_settings" "test" {
  interfaces  = %[1]s
  http_port   = %[2]d
  https_port  = %[3]d
  certificate = %[4]s
  dns_mode    = %[5]d
}

data "opnsense_ntopng_settings" "test" {
  depends_on = [opnsense_ntopng_settings.test]
}
`, interfaces, httpPort, httpsPort, cert, dnsMode)
}
