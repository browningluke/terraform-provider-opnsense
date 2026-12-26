import {
  to = opnsense_node_exporter_settings.settings
  id = "node_exporter_settings"
}

resource "opnsense_node_exporter_settings" "settings" {
  enabled              = true
  listen_address       = "192.168.1.1"
  listen_port          = 9100
  collector_cpu        = true
  collector_exec       = true
  collector_filesystem = true
  collector_loadavg    = true
  collector_meminfo    = true
  collector_netdev     = true
  collector_time       = true
  collector_zfs        = true
}
