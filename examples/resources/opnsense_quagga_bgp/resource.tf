import {
  to = opnsense_quagga_bgp.this
  id = "quagga_bgp"
}

resource "opnsense_quagga_bgp" "this" {
  enabled   = true
  as_number = "65000"
  router_id = "192.0.2.1"
  networks  = ["198.51.100.0/24"]
}
