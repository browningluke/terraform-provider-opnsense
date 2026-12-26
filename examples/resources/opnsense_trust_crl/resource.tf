resource "opnsense_trust_ca" "example" {
  description = "Example CA"
  action      = "internal"
  lifetime    = "3650"
  country     = "US"
  common_name = "example-ca.internal"
}

resource "opnsense_trust_cert" "laptop" {
  description = "Lost laptop"
  action      = "internal"
  caref       = opnsense_trust_ca.example.ref_id
  cert_type   = "usr_cert"
  country     = "US"
  common_name = "laptop.example.com"
}

# CRL signed by the CA, revoking the laptop's certificate
resource "opnsense_trust_crl" "example" {
  caref       = opnsense_trust_ca.example.ref_id
  description = "Example CA revocations"
  lifetime    = 30

  revoked_certificates = {
    (opnsense_trust_cert.laptop.ref_id) = "keyCompromise"
  }
}
