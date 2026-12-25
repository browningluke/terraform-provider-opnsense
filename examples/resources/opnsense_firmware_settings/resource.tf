import {
  to = opnsense_firmware_settings.this
  id = "firmware_settings"
}

# Use the OPNsense mirror in Amsterdam and keep the rest as it is.
resource "opnsense_firmware_settings" "this" {
  mirror = "https://pkg.opnsense.org"
}
