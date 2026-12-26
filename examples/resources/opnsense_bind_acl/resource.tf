resource "opnsense_bind_acl" "lan" {
  name     = "lan"
  networks = ["192.168.1.0/24", "fd00:1::/64"]
}
