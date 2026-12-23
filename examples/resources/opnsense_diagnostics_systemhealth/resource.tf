import {
  to = opnsense_diagnostics_systemhealth.this
  id = "diagnostics_systemhealth"
}

resource "opnsense_diagnostics_systemhealth" "this" {
  enabled = true
}
