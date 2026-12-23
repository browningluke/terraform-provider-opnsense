import {
  to = opnsense_firewall_source_nat_settings.settings
  id = "firewall_source_nat_settings"
}

resource "opnsense_firewall_source_nat_settings" "settings" {
  mode = "hybrid"
}
