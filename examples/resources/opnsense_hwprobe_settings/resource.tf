import {
  to = opnsense_hwprobe_settings.this
  id = "hwprobe_settings"
}

resource "opnsense_hwprobe_settings" "this" {
  enabled = false
}
