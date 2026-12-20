resource "opnsense_caddy_domain" "app" {
  domain = "app.example.com"
}

# Send app.example.com to two upstreams, the first one while it is healthy.
resource "opnsense_caddy_handler" "app" {
  domain           = opnsense_caddy_domain.app.id
  upstream_domains = ["192.0.2.10", "192.0.2.11"]
  upstream_port    = 8080
  lb_policy        = "first"
}
