import {
  to = opnsense_hostdiscovery_settings.settings
  id = "hostdiscovery_settings"
}

resource "opnsense_hostdiscovery_settings" "settings" {
  enabled    = true
  interfaces = ["lan", "opt1"]
}
