import {
  to = opnsense_kea_dhcpv4_settings.this
  id = "kea_dhcpv4_settings"
}

# Serve DHCPv4 on LAN with one-day leases.
resource "opnsense_kea_dhcpv4_settings" "this" {
  enabled        = true
  interfaces     = ["lan"]
  valid_lifetime = 86400
}
