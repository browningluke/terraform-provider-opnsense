resource "opnsense_bind_acl" "lan" {
  name     = "lan"
  networks = ["192.168.1.0/24"]
}

# Zone that accepts dynamic updates signed with the rndc key, e.g. from Kea DDNS
resource "opnsense_bind_domain" "lan" {
  domain_name       = "lan.example.com"
  allow_query       = [opnsense_bind_acl.lan.id]
  allow_rndc_update = true
  mail_admin        = "hostmaster@example.com"
  dns_server        = "ns.lan.example.com"
}

# Reverse zone
resource "opnsense_bind_domain" "lan_reverse" {
  domain_name = "1.168.192.in-addr.arpa"
  allow_query = [opnsense_bind_acl.lan.id]
  mail_admin  = "hostmaster@example.com"
  dns_server  = "ns.lan.example.com"
}
