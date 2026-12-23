resource "opnsense_acmeclient_certificate" "firewall" {
  name       = "firewall.example.com"
  alt_names  = ["vpn.example.com"]
  account    = opnsense_acmeclient_account.letsencrypt.id
  validation = opnsense_acmeclient_validation.cloudflare.id
  key_length = "key_ec256"
  actions    = [opnsense_acmeclient_action.restart_gui.id]
}
