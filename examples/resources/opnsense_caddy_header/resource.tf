# Pass the original host to the upstream.
resource "opnsense_caddy_header" "forwarded_host" {
  directive = "header_up"
  name      = "X-Forwarded-Host"
  value     = "{host}"
}

resource "opnsense_caddy_domain" "app" {
  domain = "app.example.com"
}

resource "opnsense_caddy_handler" "app" {
  domain           = opnsense_caddy_domain.app.id
  upstream_domains = ["192.0.2.10"]
  upstream_port    = 8080
  headers          = [opnsense_caddy_header.forwarded_host.id]
}
