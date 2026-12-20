# Route SSH-over-TLS for ssh.example.com to an internal host by SNI.
resource "opnsense_caddy_layer4_route" "ssh" {
  matcher          = "tlssni"
  domains          = ["ssh.example.com"]
  upstream_domains = ["192.0.2.20"]
  upstream_port    = 22
}
