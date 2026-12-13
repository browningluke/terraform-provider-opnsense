import {
  to = opnsense_kea_dhcpv4_settings.settings
  id = "kea_dhcpv4_settings"
}

resource "opnsense_kea_dhcpv4_settings" "settings" {
  enabled          = true
  interfaces       = ["lan", "opt1"]
  valid_lifetime   = 86400
  dhcp_socket_type = "raw"
}
