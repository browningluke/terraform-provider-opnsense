import {
  to = opnsense_firewall_alias_geoip_settings.this
  id = "firewall_alias_geoip_settings"
}

variable "maxmind_license_key" {
  type      = string
  sensitive = true
}

resource "opnsense_firewall_alias_geoip_settings" "this" {
  url = "https://download.maxmind.com/app/geoip_download?edition_id=GeoLite2-Country-CSV&license_key=${var.maxmind_license_key}&suffix=zip"
}
