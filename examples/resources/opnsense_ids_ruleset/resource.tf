# Enable the abuse.ch Feodo Tracker ruleset. The rules are downloaded by the
# rule update job once intrusion detection is enabled.
resource "opnsense_ids_ruleset" "feodo" {
  filename = "abuse.ch.feodotracker.rules"
}
