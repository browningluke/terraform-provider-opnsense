resource "opnsense_acmeclient_account" "letsencrypt" {
  name  = "letsencrypt"
  email = "admin@example.com"
  ca    = "letsencrypt"
}
