import {
  to = opnsense_bind_settings.settings
  id = "bind_settings"
}

variable "rndc_secret" {
  type      = string
  sensitive = true
}

resource "opnsense_bind_settings" "settings" {
  enabled           = true
  listen_ipv4       = ["127.0.0.1"]
  listen_ipv6       = ["::1"]
  port              = 53530
  disable_ipv6      = true
  dnssec_validation = "no"
  rndc_algorithm    = "hmac-sha512"

  # Write-only: bump the version to push a new secret.
  rndc_secret_wo         = var.rndc_secret
  rndc_secret_wo_version = 1
}
