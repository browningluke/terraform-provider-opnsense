# Advertise connected networks over BGP
resource "opnsense_quagga_bgp_redistribution" "connected" {
  redistribute = "connected"
}
