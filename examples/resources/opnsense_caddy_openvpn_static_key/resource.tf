resource "opnsense_caddy_openvpn_static_key" "vpn" {
  static_key  = file("${path.module}/ta.key")
  description = "vpn"
}

resource "opnsense_caddy_layer4_route" "vpn" {
  matcher             = "openvpn"
  openvpn_static_keys = [opnsense_caddy_openvpn_static_key.vpn.id]
  upstream_domains    = ["192.0.2.30"]
  upstream_port       = 1194
}
