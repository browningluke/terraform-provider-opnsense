resource "opnsense_bind_record" "ns" {
  domain = opnsense_bind_domain.lan.id
  name   = "ns"
  type   = "A"
  value  = "192.168.1.1"
}

resource "opnsense_bind_record" "www" {
  domain = opnsense_bind_domain.lan.id
  name   = "www"
  type   = "CNAME"
  value  = "ns.lan.example.com."
}
