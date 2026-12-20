resource "opnsense_openvpn_static_key" "example" {
  description = "tls-crypt key for example server"
  mode        = "crypt"
  key         = <<-EOT
    #
    # 2048 bit OpenVPN static key
    #
    -----BEGIN OpenVPN Static key V1-----
    # ... key bytes (16 lines) ...
    -----END OpenVPN Static key V1-----
  EOT
}

# Terraform 1.11 and later: generate the key on the firewall and keep it out of
# the state. Bump key_wo_version to rotate it.
ephemeral "opnsense_openvpn_generate_key" "server" {
  key_type = "tls-crypt"
}

resource "opnsense_openvpn_static_key" "generated" {
  description    = "tls-crypt key, never stored in state"
  mode           = "crypt"
  key_wo         = ephemeral.opnsense_openvpn_generate_key.server.key
  key_wo_version = 1
}
