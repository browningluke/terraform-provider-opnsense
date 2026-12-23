# Destroying this resource uninstalls the plugin.
resource "opnsense_firmware_plugin" "acme" {
  name = "os-acme-client"
}
