resource "opnsense_acmeclient_action" "restart_gui" {
  name = "restart-gui"
  type = "configd_restart_gui"
}

resource "opnsense_acmeclient_action" "restart_haproxy" {
  name       = "restart-haproxy"
  type       = "configd_generic"
  parameters = { configd_generic_command = "haproxy restart" }
}
