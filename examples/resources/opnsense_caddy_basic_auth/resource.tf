variable "alice_password" {
  type      = string
  sensitive = true
}

resource "opnsense_caddy_basic_auth" "alice" {
  username = "alice"
  password = var.alice_password
}

resource "opnsense_caddy_domain" "private" {
  domain     = "private.example.com"
  basic_auth = [opnsense_caddy_basic_auth.alice.id]
}
