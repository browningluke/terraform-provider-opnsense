# Blocked traffic to or from one host, selectable in Firewall > Log Files > Live View.
resource "opnsense_firewall_log_template" "blocked_host" {
  name    = "Blocked 192.0.2.10"
  filters = ["action=block", "src or dst=192.0.2.10"]
}

# Anything on WAN (device vtnet0) or to port 443.
resource "opnsense_firewall_log_template" "wan_or_https" {
  name      = "WAN or HTTPS"
  match_any = true
  filters   = ["interface=vtnet0", "dstport=443"]
}
