import {
  to = opnsense_kea_dhcpv6_settings.this
  id = "kea_dhcpv6_settings"
}

# Serve DHCPv6 on LAN.
resource "opnsense_kea_dhcpv6_settings" "this" {
  enabled     = true
  interfaces  = ["lan"]
  mac_sources = ["duid", "ipv6-link-local"]
}
