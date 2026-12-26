resource "opnsense_ids_ruleset" "feodo" {
  filename = "abuse.ch.feodotracker.rules"
}

# Drop traffic matching the Feodo Tracker rules that are set to alert.
resource "opnsense_ids_policy" "feodo_drop" {
  rulesets    = [opnsense_ids_ruleset.feodo.filename]
  actions     = ["alert"]
  new_action  = "drop"
  description = "Block botnet C2"
}
