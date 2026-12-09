# Send TCP keepalive probes after 10 minutes of idle time.
resource "opnsense_system_tunable" "keepidle" {
  tunable     = "net.inet.tcp.keepidle"
  value       = "600000"
  description = "Probe idle TCP connections after 10 minutes"
}
