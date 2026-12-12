resource "opnsense_interfaces_vip" "proxyarp_example_vip" {
  mode        = "proxyarp"
  interface   = "wan"
  network     = "192.168.0.189/32"
  description = "proxyarp example vip"
}

resource "opnsense_interfaces_vip" "ipalias_example_vip" {
  mode        = "ipalias"
  interface   = "wan"
  network     = "192.168.0.166/32"
  description = "ipalias example vip"
}

# `interface` takes the identifier (wan, lan, optN), not the description.
# For an assigned interface, reference the assignment's id.
resource "opnsense_interfaces_vip" "iot_example_vip" {
  mode        = "ipalias"
  interface   = opnsense_interfaces_assignment.iot.id
  network     = "10.30.0.2/32"
  description = "iot example vip"
}
