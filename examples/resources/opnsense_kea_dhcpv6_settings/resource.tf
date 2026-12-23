import {
  to = opnsense_kea_dhcpv6_settings.settings
  id = "kea_dhcpv6_settings"
}

resource "opnsense_kea_dhcpv6_settings" "settings" {
  enabled        = true
  interfaces     = ["lan", "opt1"]
  valid_lifetime = 4000
  mac_sources    = ["ipv6-link-local"]
}
