# Option 43 (vendor specific information) pointing UniFi devices at a controller.
resource "opnsense_kea_dhcpv4_option" "unifi" {
  code        = 43
  encoding    = "hex"
  data        = "0104c0a8010a" # sub-option 1, length 4, 192.168.1.10
  description = "Unifi controller"
}

resource "opnsense_kea_dhcpv4_subnet" "management" {
  subnet      = "192.168.1.0/24"
  options     = [opnsense_kea_dhcpv4_option.unifi.id]
  description = "Management"
}
