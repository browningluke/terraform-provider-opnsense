import {
  to = opnsense_bind_settings.this
  id = "bind_settings"
}

variable "rndc_secret" {
  type      = string
  sensitive = true
}

resource "opnsense_bind_settings" "this" {
  enabled           = true
  listen_ipv4       = ["127.0.0.1"]
  listen_ipv6       = ["::1"]
  port              = 53530
  dnssec_validation = "auto"

  # Write-only (Terraform 1.11+): bump the version to send a new key.
  rndc_secret_wo         = var.rndc_secret
  rndc_secret_wo_version = 1
}
