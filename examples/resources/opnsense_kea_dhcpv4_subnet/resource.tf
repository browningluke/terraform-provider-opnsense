# Minimal example
resource "opnsense_kea_dhcpv4_subnet" "lan" {
  subnet      = "10.8.0.0/16"
  description = "LAN"
}

# Full resource
resource "opnsense_kea_dhcpv4_subnet" "example" {
  subnet = "10.8.0.0/16"

  next_server = "10.8.0.1"

  match_client_id = false

  auto_collect = false

  static_routes = [
    {
      destination_ip = "10.10.10.10"
      router_ip      = "10.8.0.1"
    },
    {
      destination_ip = "10.10.10.11"
      router_ip      = "10.8.50.1"
    }
  ]

  pools = [
    "10.8.2.1-10.8.2.100",
    "10.8.2.101-10.8.2.200",
    "10.8.3.0/24"
  ]

  routers = [
    "10.8.0.1",
    "10.8.50.2"
  ]

  dns_servers = [
    "10.8.0.160",
    "10.8.0.161"
  ]

  domain_name = "example.com"

  domain_search = [
    "search.example.com",
    "search2.example.com"
  ]

  ntp_servers = [
    "10.10.101.10",
    "10.10.101.11"
  ]

  time_servers = [
    "10.10.101.10",
    "10.10.101.11"
  ]

  tftp_server   = "tftp.example.com"
  tftp_bootfile = "bootfile.txt"

  description = "EXAMPLE"
}

# Dynamic DNS: send forward and reverse updates for leases to BIND,
# signed with a TSIG key
resource "opnsense_kea_dhcpv4_subnet" "ddns" {
  subnet = "192.168.20.0/24"
  pools  = ["192.168.20.100 - 192.168.20.200"]

  ddns_forward_zone      = "lan.example.com"
  ddns_reverse_zone      = "20.168.192.in-addr.arpa"
  ddns_qualifying_suffix = "lan.example.com"
  ddns_dns_server        = "127.0.0.1"
  ddns_dns_port          = 53530
  ddns_domain_key_name   = "rndc-key"
  # Write-only: bump the version to send a new secret.
  ddns_domain_key_secret_wo         = var.tsig_secret
  ddns_domain_key_secret_wo_version = 1
  ddns_domain_key_algorithm         = "hmac-sha512"
  ddns_override_client_update       = true
  ddns_conflict_resolution_mode     = "no-check-with-dhcid"
}
