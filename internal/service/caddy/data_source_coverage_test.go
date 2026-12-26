package caddy_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// dsCovPairs pairs id, attrs and every attribute in the data source's state
// (which covers set elements) with the resource.
func dsCovPairs(typ string, attrs ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		d := "data." + typ + ".test"
		ds, ok := s.RootModule().Resources[d]
		if !ok {
			return fmt.Errorf("%s not found in state", d)
		}
		keys := append([]string{"id"}, attrs...)
		for k := range ds.Primary.Attributes {
			if k != "%" {
				keys = append(keys, k)
			}
		}
		var checks []resource.TestCheckFunc
		for _, k := range keys {
			checks = append(checks, resource.TestCheckResourceAttrPair(d, k, typ+".test", k))
		}
		return resource.ComposeAggregateTestCheckFunc(checks...)(s)
	}
}

// Only touches logging fields whose test VM values are the plugin defaults;
// the last step puts them back.
func TestAccCaddySettingsDataSource(t *testing.T) {
	caddyPreCheck(t)

	config := func(body string) string {
		return `
resource "opnsense_caddy_settings" "test" {
  ` + body + `
}

data "opnsense_caddy_settings" "test" {
  depends_on = [opnsense_caddy_settings.test]
}
`
	}
	pairs := dsCovPairs("opnsense_caddy_settings", "auth_provider", "auth_to_domain", "auth_to_port", "auth_to_protocol", "auth_to_uri", "client_ip_headers.#", "copy_headers.#", "dyndns_check_http", "dyndns_check_interface", "dyndns_check_interval", "dyndns_ip_versions", "dyndns_ttl", "dyndns_update_only", "enable_layer4", "enabled", "grace_period", "http_port", "http_versions.#", "https_port", "log_access_json", "log_access_json_keep_days", "log_credentials", "log_level", "proxy_protocol_sources.#", "run_as", "strict_sni_host", "timeout_idle", "timeout_read_body", "timeout_read_header", "timeout_write", "tls_auto_https", "tls_dns_api_key", "tls_dns_disable_propagation_timeout", "tls_dns_ech_domain", "tls_dns_propagation_delay", "tls_dns_propagation_resolvers", "tls_dns_propagation_timeout", "tls_dns_provider", "tls_email", "trusted_proxies")
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_caddy_settings" "test" {}`,
				ResourceName:       "opnsense_caddy_settings.test",
				ImportState:        true,
				ImportStateId:      "caddy_settings",
				ImportStatePersist: true,
			},
			{Config: config(`log_credentials           = true
  log_access_json_keep_days = 20`), Check: pairs},
			{Config: config(`log_credentials           = false
  log_access_json_keep_days = 10`), Check: pairs},
		},
	})
}
