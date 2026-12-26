resource "opnsense_interfaces_lagg" "example" {
  members        = ["igb2", "igb3"]
  protocol       = "failover"
  primary_member = "igb2"
  description    = "Uplink failover pair"
}
