import {
  to = opnsense_ntopng_settings.this
  id = "ntopng_settings"
}

resource "opnsense_ntopng_settings" "this" {
  enabled     = true
  http_port   = 3000
  https_port  = 3001
  certificate = opnsense_trust_cert.ntopng.ref_id
  dns_mode    = 0
}
