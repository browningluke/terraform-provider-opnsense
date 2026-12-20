resource "opnsense_caddy_access_list" "lan" {
  name       = "lan"
  client_ips = ["192.168.1.0/24"]
}

resource "opnsense_caddy_domain" "admin" {
  domain      = "admin.example.com"
  access_list = opnsense_caddy_access_list.lan.id
}
