import {
  to = opnsense_firewallmap_settings.this
  id = "firewallmap_settings"
}

resource "opnsense_firewallmap_settings" "this" {
  threat_lists   = ["FWMAP_ET_Compromised", "FWMAP_Feodo", "FWMAP_Spamhaus_DROP"]
  record_threats = true
  audit_log      = true
  update_days    = 3
}
