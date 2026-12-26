import {
  to = opnsense_kea_ddns_settings.this
  id = "kea_ddns_settings"
}

# Run the DHCP-DDNS server; the subnets' ddns_* attributes say where updates go.
resource "opnsense_kea_ddns_settings" "this" {
  enabled = true
}
