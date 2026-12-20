resource "opnsense_caddy_domain" "app" {
  domain      = "app.example.com"
  description = "Internal app"
}
