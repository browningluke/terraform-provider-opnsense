# Option 43 (vendor specific information) pointing UniFi devices at a controller.
resource "opnsense_kea_dhcpv4_option" "unifi" {
  code        = 43
  encoding    = "hex"
  data        = "0104c000020a" # sub-option 1, length 4, 192.0.2.10
  description = "UniFi controller"
}
