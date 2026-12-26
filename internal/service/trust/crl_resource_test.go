package trust_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"regexp"
	"testing"
	"time"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/trust"
	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccTrustCrlResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCrlDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccTrustCrlConfig(`
  description = "tfacc-crl"
  lifetime    = 30
  revoked_certificates = {
    (opnsense_trust_cert.test.ref_id) = "keyCompromise"
  }`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair("opnsense_trust_crl.test", "id", "opnsense_trust_ca.test", "ref_id"),
					resource.TestCheckResourceAttrPair("opnsense_trust_crl.test", "caref", "opnsense_trust_ca.test", "ref_id"),
					resource.TestCheckResourceAttr("opnsense_trust_crl.test", "description", "tfacc-crl"),
					resource.TestCheckResourceAttr("opnsense_trust_crl.test", "lifetime", "30"),
					resource.TestCheckResourceAttr("opnsense_trust_crl.test", "serial", "1"),
					resource.TestCheckResourceAttr("opnsense_trust_crl.test", "revoked_certificates.%", "1"),
					resource.TestCheckNoResourceAttr("opnsense_trust_crl.test", "text"),
					testAccCheckCrlRevokes("opnsense_trust_crl.test", "opnsense_trust_cert.test", 1, 30),
				),
			},
			{
				ResourceName:      "opnsense_trust_crl.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccTrustCrlConfig(`
  description = "tfacc-crl-updated"
  lifetime    = 30
  revoked_certificates = {
    (opnsense_trust_cert.test.ref_id) = "superseded"
  }`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_trust_crl.test", "description", "tfacc-crl-updated"),
					resource.TestCheckResourceAttr("opnsense_trust_crl.test", "serial", "2"),
					testAccCheckCrlRevokes("opnsense_trust_crl.test", "opnsense_trust_cert.test", 4, 30),
				),
			},
			// Every optional attribute unset: no revocations, default lifetime.
			{
				Config: testAccTrustCrlConfig(`
  description = "tfacc-crl-updated"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_trust_crl.test", "lifetime", "9999"),
					resource.TestCheckResourceAttr("opnsense_trust_crl.test", "revoked_certificates.%", "0"),
					resource.TestCheckResourceAttr("opnsense_trust_crl.test", "serial", "3"),
					testAccCheckCrlRevokes("opnsense_trust_crl.test", "", 0, 0),
				),
			},
		},
	})
}

// TestAccTrustCrlResource_Existing imports a CRL as text (OPNsense method "Import existing").
func TestAccTrustCrlResource_Existing(t *testing.T) {
	crl := testAccCrlPEM(t)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCrlDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccTrustCrlConfig(fmt.Sprintf(`
  description = "tfacc-crl-imported"
  text        = %q`, crl)),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_trust_crl.test", "text", crl),
					resource.TestCheckResourceAttr("opnsense_trust_crl.test", "revoked_certificates.%", "0"),
				),
			},
			{
				ResourceName:      "opnsense_trust_crl.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccTrustCrlConfig(`
  description = "tfacc-crl-imported"
  text        = "not a crl"`),
				ExpectError: regexp.MustCompile(`Invalid\s+CRL\s+provided`),
			},
		},
	})
}

func TestAccTrustCrlDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccTrustCrlConfig(`
  description = "tfacc-crl"
  revoked_certificates = {
    (opnsense_trust_cert.test.ref_id) = "cessationOfOperation"
  }`) + `
data "opnsense_trust_crl" "test" {
  id = opnsense_trust_crl.test.id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair("data.opnsense_trust_crl.test", "id", "opnsense_trust_crl.test", "id"),
					resource.TestCheckResourceAttrPair("data.opnsense_trust_crl.test", "caref", "opnsense_trust_crl.test", "caref"),
					resource.TestCheckResourceAttrPair("data.opnsense_trust_crl.test", "description", "opnsense_trust_crl.test", "description"),
					resource.TestCheckResourceAttrPair("data.opnsense_trust_crl.test", "lifetime", "opnsense_trust_crl.test", "lifetime"),
					resource.TestCheckResourceAttrPair("data.opnsense_trust_crl.test", "serial", "opnsense_trust_crl.test", "serial"),
					resource.TestCheckResourceAttrPair("data.opnsense_trust_crl.test", "revoked_certificates.%", "opnsense_trust_crl.test", "revoked_certificates.%"),
					resource.TestCheckResourceAttr("data.opnsense_trust_crl.test", "revoked_certificates.%", "1"),
					resource.TestCheckNoResourceAttr("data.opnsense_trust_crl.test", "text"),
				),
			},
		},
	})
}

func testAccTrustCrlConfig(crl string) string {
	return `
resource "opnsense_trust_ca" "test" {
  description = "tfacc-crl-ca"
  action      = "internal"
  lifetime    = "3650"
  country     = "US"
  common_name = "tfacc-crl-ca.example.com"
}

resource "opnsense_trust_cert" "test" {
  description = "tfacc-crl-cert"
  action      = "internal"
  caref       = opnsense_trust_ca.test.ref_id
  cert_type   = "server_cert"
  lifetime    = "30"
  country     = "US"
  common_name = "tfacc-crl.example.com"
}

resource "opnsense_trust_crl" "test" {
  caref = opnsense_trust_ca.test.ref_id` + crl + `
}
`
}

func testAccTrustClient() *trust.Controller {
	return &trust.Controller{Api: api.NewClient(api.Options{
		Uri:           os.Getenv("OPNSENSE_URI"),
		APIKey:        os.Getenv("OPNSENSE_API_KEY"),
		APISecret:     os.Getenv("OPNSENSE_API_SECRET"),
		AllowInsecure: os.Getenv("OPNSENSE_ALLOW_INSECURE") == "true",
		MinBackoff:    1,
		MaxBackoff:    30,
		MaxRetries:    4,
	})}
}

// testAccCheckCrlRevokes parses the CRL OPNsense signed and checks that it lists
// exactly the certificate's serial with the given reason code (none when cert
// is ""), and that its next update is lifetimeDays after this update (0: no
// expiry, which OPNsense uses when the lifetime ends after 2049).
func testAccCheckCrlRevokes(crlName, certName string, reason, lifetimeDays int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		res, err := testAccTrustClient().CrlGet(context.Background(), s.RootModule().Resources[crlName].Primary.ID)
		if err != nil {
			return err
		}
		block, _ := pem.Decode([]byte(res.Crl.Text))
		if block == nil {
			return fmt.Errorf("CRL text is not PEM: %q", res.Crl.Text)
		}
		rl, err := x509.ParseRevocationList(block.Bytes)
		if err != nil {
			return err
		}
		if lifetimeDays == 0 {
			if rl.NextUpdate.Year() != 9999 {
				return fmt.Errorf("CRL next update %s, want 9999-12-31 (no expiry)", rl.NextUpdate)
			}
		} else if days := int(rl.NextUpdate.Sub(rl.ThisUpdate).Hours() / 24); days != lifetimeDays {
			return fmt.Errorf("CRL valid for %d days, want %d", days, lifetimeDays)
		}
		if certName == "" {
			if len(rl.RevokedCertificateEntries) != 0 {
				return fmt.Errorf("CRL revokes %d certificates, want none", len(rl.RevokedCertificateEntries))
			}
			return nil
		}
		certBlock, _ := pem.Decode([]byte(s.RootModule().Resources[certName].Primary.Attributes["crt"]))
		if certBlock == nil {
			return fmt.Errorf("%s crt is not PEM", certName)
		}
		cert, err := x509.ParseCertificate(certBlock.Bytes)
		if err != nil {
			return err
		}
		e := rl.RevokedCertificateEntries
		if len(e) != 1 || e[0].SerialNumber.Cmp(cert.SerialNumber) != 0 || e[0].ReasonCode != reason {
			return fmt.Errorf("CRL entries %+v, want serial %s reason %d", e, cert.SerialNumber, reason)
		}
		return nil
	}
}

func testAccCheckCrlDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "opnsense_trust_crl" {
			continue
		}
		res, err := testAccTrustClient().CrlGet(context.Background(), rs.Primary.ID)
		if err != nil {
			return err
		}
		if res.Crl.Description != "" {
			return fmt.Errorf("CRL of CA %s still exists", rs.Primary.ID)
		}
	}
	return nil
}

// testAccCrlPEM returns a CRL signed by a throwaway CA, to import as text.
func testAccCrlPEM(t *testing.T) string {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "tfacc-crl-import-ca"},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	ca, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	crl, err := x509.CreateRevocationList(rand.Reader, &x509.RevocationList{
		Number:     big.NewInt(1),
		ThisUpdate: time.Now(),
		NextUpdate: time.Now().Add(24 * time.Hour),
		RevokedCertificateEntries: []x509.RevocationListEntry{
			{SerialNumber: big.NewInt(42), RevocationTime: time.Now()},
		},
	}, ca, key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "X509 CRL", Bytes: crl}))
}
