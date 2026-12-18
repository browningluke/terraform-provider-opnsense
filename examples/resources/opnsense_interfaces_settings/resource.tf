import {
  to = opnsense_interfaces_settings.settings
  id = "interfaces_settings"
}

resource "opnsense_interfaces_settings" "settings" {
  disable_checksum_offloading      = true
  disable_segmentation_offloading  = true
  disable_large_receive_offloading = true
  disable_vlan_hw_filter           = "1"
  dhcp6_ra_timeout                 = 10
}
