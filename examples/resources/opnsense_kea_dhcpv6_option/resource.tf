# Option 23 (DNS recursive name servers) for one subnet.
resource "opnsense_kea_dhcpv6_option" "dns" {
  code        = 23
  encoding    = "ipv6-address"
  data        = "2001:db8::53"
  description = "Internal resolver"
}

resource "opnsense_kea_dhcpv6_subnet" "lan" {
  subnet      = "2001:db8:1::/64"
  interface   = "lan"
  options     = [opnsense_kea_dhcpv6_option.dns.id]
  description = "LAN"
}
