# Singleton: import it first, then manage it.
import {
  to = opnsense_kea_ddns_settings.this
  id = "kea_ddns_settings"
}

resource "opnsense_kea_ddns_settings" "this" {
  enabled     = true
  server_ip   = "127.0.0.1"
  server_port = 53001
}
