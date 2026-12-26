resource "opnsense_auth_user" "automation" {
  name       = "automation"
  privileges = ["page-diagnostics-arptable"]
}

resource "opnsense_auth_user_api_key" "automation" {
  username = opnsense_auth_user.automation.name
}

# The secret is only known to the resource that created the key.
output "automation_api_secret" {
  value     = opnsense_auth_user_api_key.automation.secret
  sensitive = true
}
