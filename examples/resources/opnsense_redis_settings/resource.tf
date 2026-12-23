import {
  to = opnsense_redis_settings.this
  id = "redis_settings"
}

resource "opnsense_redis_settings" "this" {
  enabled           = true
  listen_interfaces = ["lan"]
  protected_mode    = true
  port              = 6379
  password          = var.redis_password
  max_memory_policy = "noeviction"
}
