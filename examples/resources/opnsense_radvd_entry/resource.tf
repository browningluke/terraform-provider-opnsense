# SLAAC and stateful DHCPv6 (e.g. from dnsmasq) on a track6 interface.
resource "opnsense_radvd_entry" "lan" {
  interface = "lan"
  mode      = "assist"
}

# SLAAC only, with explicit DNS servers (RDNSS) and search domain (DNSSL).
resource "opnsense_radvd_entry" "iot" {
  interface = "opt2"
  mode      = "unmanaged"
  rdnss     = ["2001:db8:2::1"]
  dnssl     = ["iot.home.example"]
}
