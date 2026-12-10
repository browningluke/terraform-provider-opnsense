package trust_test

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccTrustCertResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccTrustCertResourceConfig("Test Cert", "server.example.com", "server.example.com"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_trust_cert.test", "description", "Test Cert"),
					resource.TestCheckResourceAttr("opnsense_trust_cert.test", "action", "internal"),
					resource.TestCheckResourceAttr("opnsense_trust_cert.test", "common_name", "server.example.com"),
					resource.TestCheckResourceAttr("opnsense_trust_cert.test", "cert_type", "server_cert"),
					resource.TestCheckResourceAttr("opnsense_trust_cert.test", "altnames_dns", "server.example.com"),
					resource.TestCheckResourceAttrSet("opnsense_trust_cert.test", "id"),
					resource.TestCheckResourceAttrSet("opnsense_trust_cert.test", "ref_id"),
					resource.TestCheckResourceAttrSet("opnsense_trust_cert.test", "crt"),
					resource.TestCheckResourceAttrSet("opnsense_trust_cert.test", "crt_payload"),
					resource.TestCheckResourceAttrSet("opnsense_trust_cert.test", "valid_to"),
					// A non-default lifetime must survive the read after create (#228) and reach the certificate.
					resource.TestCheckResourceAttr("opnsense_trust_cert.test", "lifetime", "47"),
					testAccCheckCertValidityDays("opnsense_trust_cert.test", 47),
				),
			},
			{
				ResourceName:            "opnsense_trust_cert.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"action", "lifetime", "prv", "prv_payload"},
			},
			{
				Config: testAccTrustCertResourceConfig("Test Cert Updated", "server.example.com", "server.example.com"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_trust_cert.test", "description", "Test Cert Updated"),
				),
			},
		},
	})
}

func TestAccTrustCertDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccTrustCertDataSourceConfig("Test Cert", "server.example.com", "server.example.com"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.opnsense_trust_cert.test", "description", "Test Cert"),
					resource.TestCheckResourceAttr("data.opnsense_trust_cert.test", "common_name", "server.example.com"),
					resource.TestCheckResourceAttrSet("data.opnsense_trust_cert.test", "crt"),
					resource.TestCheckResourceAttrSet("data.opnsense_trust_cert.test", "prv"),
					resource.TestCheckResourceAttrSet("data.opnsense_trust_cert.test", "crt_payload"),
				),
			},
		},
	})
}

func testAccTrustCertDataSourceConfig(description, commonName, altnamesDns string) string {
	return fmt.Sprintf(`
resource "opnsense_trust_ca" "test_ca" {
  description = "Test CA for Cert"
  action      = "internal"
  key_type    = "2048"
  digest      = "sha256"
  lifetime    = "3650"
  country     = "US"
  common_name = "test-ca.example.com"
}

resource "opnsense_trust_cert" "test" {
  description   = %[1]q
  action        = "internal"
  caref         = opnsense_trust_ca.test_ca.ref_id
  key_type      = "2048"
  digest        = "sha256"
  cert_type     = "server_cert"
  lifetime      = "397"
  country       = "US"
  common_name   = %[2]q
  altnames_dns  = %[3]q
}

data "opnsense_trust_cert" "test" {
  id = opnsense_trust_cert.test.id
}
`, description, commonName, altnamesDns)
}

func testAccTrustCertResourceConfig(description, commonName, altnamesDns string) string {
	return fmt.Sprintf(`
resource "opnsense_trust_ca" "test_ca" {
  description = "Test CA for Cert"
  action      = "internal"
  key_type    = "2048"
  digest      = "sha256"
  lifetime    = "3650"
  country     = "US"
  common_name = "test-ca.example.com"
}

resource "opnsense_trust_cert" "test" {
  description   = %[1]q
  action        = "internal"
  caref         = opnsense_trust_ca.test_ca.ref_id
  key_type      = "2048"
  digest        = "sha256"
  cert_type     = "server_cert"
  lifetime      = "47"
  country       = "US"
  common_name   = %[2]q
  altnames_dns  = %[3]q
}
`, description, commonName, altnamesDns)
}

// testAccCheckCertValidityDays checks that valid_to - valid_from (Unix seconds) is the lifetime in days.
func testAccCheckCertValidityDays(name string, days int64) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("%s not found", name)
		}
		from, err1 := strconv.ParseInt(rs.Primary.Attributes["valid_from"], 10, 64)
		to, err2 := strconv.ParseInt(rs.Primary.Attributes["valid_to"], 10, 64)
		if err1 != nil || err2 != nil {
			return fmt.Errorf("valid_from %q / valid_to %q are not Unix timestamps", rs.Primary.Attributes["valid_from"], rs.Primary.Attributes["valid_to"])
		}
		if got := (to - from) / 86400; got != days {
			return fmt.Errorf("certificate is valid for %d days, want %d", got, days)
		}
		return nil
	}
}
