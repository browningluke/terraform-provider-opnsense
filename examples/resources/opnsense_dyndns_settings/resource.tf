import {
  to = opnsense_dyndns_settings.settings
  id = "dyndns_settings"
}

resource "opnsense_dyndns_settings" "settings" {
  enabled    = true
  allow_ipv6 = true
  backend    = "opnsense"
}
