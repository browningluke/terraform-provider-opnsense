import {
  to = opnsense_interfaces_settings.this
  id = "interfaces_settings"
}

resource "opnsense_interfaces_settings" "this" {
  disable_checksum_offloading      = true
  disable_segmentation_offloading  = true
  disable_large_receive_offloading = true
  vlan_hw_filter                   = "default"
  dhcp6_ra_timeout                 = 10
}
