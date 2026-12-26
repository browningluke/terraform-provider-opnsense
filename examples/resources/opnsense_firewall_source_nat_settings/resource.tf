import {
  to = opnsense_firewall_source_nat_settings.this
  id = "firewall_source_nat_settings"
}

resource "opnsense_firewall_source_nat_settings" "this" {
  mode = "hybrid"
}
