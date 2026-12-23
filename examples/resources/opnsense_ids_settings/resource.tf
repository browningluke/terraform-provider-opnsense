import {
  to = opnsense_ids_settings.this
  id = "ids_settings"
}

resource "opnsense_ids_settings" "this" {
  enabled       = true
  mode          = "pcap"
  interfaces    = ["wan"]
  home_networks = ["192.168.0.0/16", "10.0.0.0/8", "172.16.0.0/12"]
  log_rotate    = "W0D23"
}
