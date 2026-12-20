# Subdomains hang off a wildcard domain, which needs a DNS-01 challenge or a custom certificate.
resource "opnsense_caddy_domain" "wildcard" {
  domain        = "*.example.com"
  dns_challenge = true
}

resource "opnsense_caddy_subdomain" "git" {
  domain    = opnsense_caddy_domain.wildcard.id
  subdomain = "git.example.com"
}
