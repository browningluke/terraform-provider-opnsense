package caddy_test

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// caddyPreCheck skips without TF_ACC and without the os-caddy plugin.
func caddyPreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-caddy", "/api/caddy/general/get")
}

func caddyAPI(method, path string, body any) (*http.Response, error) {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, os.Getenv("OPNSENSE_URI")+"/api/"+path, r)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.SetBasicAuth(os.Getenv("OPNSENSE_API_KEY"), os.Getenv("OPNSENSE_API_SECRET"))
	client := &http.Client{Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: os.Getenv("OPNSENSE_ALLOW_INSECURE") == "true"},
	}}
	return client.Do(req)
}

// testAccCheckCaddyfile checks the Caddyfile OPNsense rendered from the
// resources, which only happens while Caddy is enabled.
func testAccCheckCaddyfile(want ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		resp, err := caddyAPI(http.MethodGet, "caddy/diagnostics/caddyfile", nil)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		var out struct {
			Content string `json:"content"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			return err
		}
		// Template versions differ in indentation and spacing, so compare with
		// runs of blanks collapsed.
		content := regexp.MustCompile(`[ \t]+`).ReplaceAllString(out.Content, " ")
		for _, w := range want {
			if !strings.Contains(content, w) {
				return fmt.Errorf("Caddyfile does not contain %q:\n%s", w, content)
			}
		}
		return nil
	}
}

// testAccDisableCaddy runs after destroy, which leaves the settings singleton
// in place: a failed step would otherwise leave Caddy running for later tests.
func testAccDisableCaddy(*terraform.State) error {
	for _, c := range []struct {
		path string
		body any
	}{
		{"caddy/general/set", map[string]any{"caddy": map[string]any{"general": map[string]string{"enabled": "0"}}}},
		{"caddy/service/reconfigure", map[string]any{}},
	} {
		resp, err := caddyAPI(http.MethodPost, c.path, c.body)
		if err != nil {
			return err
		}
		resp.Body.Close()
	}
	return nil
}

// testAccCaddyConfig links every object type the way the GUI does. Caddy runs
// on high ports over plain HTTP so it never asks an ACME CA for a certificate.
func testAccCaddyConfig(enabled bool, step, password, upstreams, aclExtra string) string {
	return fmt.Sprintf(`
resource "opnsense_caddy_settings" "test" {
  enabled    = %[1]t
  http_port  = 18080
  https_port = 18443
}

resource "opnsense_caddy_access_list" "test" {
  name       = "tfacc"
  client_ips = ["192.0.2.0/24", "198.51.100.7"]
  %[5]s
}

resource "opnsense_caddy_basic_auth" "test" {
  username    = "tfacc"
  password    = %[3]q
  description = "tf-acc-%[2]s"
}

resource "opnsense_caddy_header" "test" {
  directive   = "header_up"
  name        = "X-Tf-Acc"
  value       = "%[2]s"
  description = "tf-acc-%[2]s"
}

resource "opnsense_caddy_domain" "test" {
  domain      = "*.tf-acc.example.com"
  protocol    = "http"
  access_list = opnsense_caddy_access_list.test.id
  basic_auth  = [opnsense_caddy_basic_auth.test.id]
  description = "tf-acc-%[2]s"
}

resource "opnsense_caddy_subdomain" "test" {
  domain      = opnsense_caddy_domain.test.id
  subdomain   = "app.tf-acc.example.com"
  description = "tf-acc-%[2]s"
}

resource "opnsense_caddy_handler" "test" {
  domain            = opnsense_caddy_domain.test.id
  subdomain         = opnsense_caddy_subdomain.test.id
  headers           = [opnsense_caddy_header.test.id]
  upstream_domains  = %[4]s
  upstream_port     = 8080
  upstream_protocol = "https"
  lb_policy         = "first"
  description       = "tf-acc-%[2]s"

  depends_on = [opnsense_caddy_settings.test]
}

resource "opnsense_caddy_openvpn_static_key" "test" {
  static_key  = "tf-acc-static-key"
  description = "tf-acc-%[2]s"
}

resource "opnsense_caddy_layer4_route" "test" {
  matcher             = "openvpn"
  openvpn_static_keys = [opnsense_caddy_openvpn_static_key.test.id]
  upstream_domains    = ["192.0.2.20"]
  upstream_port       = 1194
  remote_ips          = ["192.0.2.0/24"]
  description         = "tf-acc-%[2]s"
}

data "opnsense_caddy_access_list" "test" {
  id = opnsense_caddy_access_list.test.id
}

data "opnsense_caddy_basic_auth" "test" {
  id = opnsense_caddy_basic_auth.test.id
}

data "opnsense_caddy_header" "test" {
  id = opnsense_caddy_header.test.id
}

data "opnsense_caddy_domain" "test" {
  id = opnsense_caddy_domain.test.id
}

data "opnsense_caddy_subdomain" "test" {
  id = opnsense_caddy_subdomain.test.id
}

data "opnsense_caddy_handler" "test" {
  id = opnsense_caddy_handler.test.id
}

data "opnsense_caddy_openvpn_static_key" "test" {
  id = opnsense_caddy_openvpn_static_key.test.id
}

data "opnsense_caddy_layer4_route" "test" {
  id = opnsense_caddy_layer4_route.test.id
}
`, enabled, step, password, upstreams, aclExtra)
}

func TestAccCaddyResources(t *testing.T) {
	caddyPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccDisableCaddy,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_caddy_settings" "test" {}`,
				ResourceName:       "opnsense_caddy_settings.test",
				ImportState:        true,
				ImportStateId:      "caddy_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccCaddyConfig(true, "first", "tf-acc-secret", `["192.0.2.11", "192.0.2.10"]`, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Defaults of an access list with every optional attribute omitted.
					resource.TestCheckResourceAttr("opnsense_caddy_access_list.test", "invert", "false"),
					resource.TestCheckResourceAttr("opnsense_caddy_access_list.test", "request_matcher", "client_ip"),
					resource.TestCheckNoResourceAttr("opnsense_caddy_access_list.test", "http_response_code"),
					resource.TestCheckResourceAttr("opnsense_caddy_domain.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_caddy_domain.test", "protocol", "http"),
					resource.TestCheckResourceAttrPair("opnsense_caddy_domain.test", "access_list", "opnsense_caddy_access_list.test", "id"),
					resource.TestCheckResourceAttrPair("opnsense_caddy_domain.test", "basic_auth.0", "opnsense_caddy_basic_auth.test", "id"),
					resource.TestCheckResourceAttrPair("opnsense_caddy_subdomain.test", "domain", "opnsense_caddy_domain.test", "id"),
					resource.TestCheckResourceAttrPair("opnsense_caddy_handler.test", "subdomain", "opnsense_caddy_subdomain.test", "id"),
					resource.TestCheckResourceAttr("opnsense_caddy_handler.test", "upstream_domains.0", "192.0.2.11"),
					resource.TestCheckResourceAttr("opnsense_caddy_handler.test", "handle_type", "handle"),
					resource.TestCheckResourceAttr("opnsense_caddy_handler.test", "directive", "reverse_proxy"),
					resource.TestCheckResourceAttrPair("opnsense_caddy_layer4_route.test", "openvpn_static_keys.0", "opnsense_caddy_openvpn_static_key.test", "id"),
					resource.TestCheckResourceAttrSet("opnsense_caddy_layer4_route.test", "sequence"),
					resource.TestCheckResourceAttr("opnsense_caddy_layer4_route.test", "routing_type", "listener_wrappers"),
					resource.TestCheckResourceAttrPair("data.opnsense_caddy_access_list.test", "client_ips.#", "opnsense_caddy_access_list.test", "client_ips.#"),
					resource.TestCheckResourceAttrPair("data.opnsense_caddy_basic_auth.test", "username", "opnsense_caddy_basic_auth.test", "username"),
					resource.TestCheckResourceAttrPair("data.opnsense_caddy_header.test", "name", "opnsense_caddy_header.test", "name"),
					resource.TestCheckResourceAttrPair("data.opnsense_caddy_domain.test", "domain", "opnsense_caddy_domain.test", "domain"),
					resource.TestCheckResourceAttrPair("data.opnsense_caddy_subdomain.test", "subdomain", "opnsense_caddy_subdomain.test", "subdomain"),
					resource.TestCheckResourceAttrPair("data.opnsense_caddy_handler.test", "upstream_domains.1", "opnsense_caddy_handler.test", "upstream_domains.1"),
					resource.TestCheckResourceAttrPair("data.opnsense_caddy_openvpn_static_key.test", "description", "opnsense_caddy_openvpn_static_key.test", "description"),
					resource.TestCheckResourceAttrPair("data.opnsense_caddy_layer4_route.test", "upstream_port", "opnsense_caddy_layer4_route.test", "upstream_port"),
					// What Caddy is actually given: upstream order and protocol, the header, the access list.
					testAccCheckCaddyfile(
						"http://*.tf-acc.example.com",
						"reverse_proxy https://192.0.2.11:8080 https://192.0.2.10:8080",
						"lb_policy first",
						`header_up X-Tf-Acc "first"`,
						"not client_ip 192.0.2.0/24 198.51.100.7",
						"basic_auth", // 26.7 adds the hash algorithm: "basic_auth bcrypt"
					),
				),
			},
			{ResourceName: "opnsense_caddy_access_list.test", ImportState: true, ImportStateVerify: true},
			// OPNsense keeps only a hash of the password.
			{ResourceName: "opnsense_caddy_basic_auth.test", ImportState: true, ImportStateVerify: true, ImportStateVerifyIgnore: []string{"password"}},
			{ResourceName: "opnsense_caddy_header.test", ImportState: true, ImportStateVerify: true},
			{ResourceName: "opnsense_caddy_domain.test", ImportState: true, ImportStateVerify: true},
			{ResourceName: "opnsense_caddy_subdomain.test", ImportState: true, ImportStateVerify: true},
			{ResourceName: "opnsense_caddy_handler.test", ImportState: true, ImportStateVerify: true},
			{ResourceName: "opnsense_caddy_openvpn_static_key.test", ImportState: true, ImportStateVerify: true},
			{ResourceName: "opnsense_caddy_layer4_route.test", ImportState: true, ImportStateVerify: true},
			{
				Config: testAccCaddyConfig(true, "second", "tf-acc-secret-2", `["192.0.2.10", "192.0.2.12"]`,
					`invert = true
  http_response_code = 403
  description = "tf-acc-second"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_caddy_access_list.test", "invert", "true"),
					resource.TestCheckResourceAttr("opnsense_caddy_access_list.test", "http_response_code", "403"),
					resource.TestCheckResourceAttr("opnsense_caddy_basic_auth.test", "password", "tf-acc-secret-2"),
					resource.TestCheckResourceAttr("opnsense_caddy_header.test", "value", "second"),
					resource.TestCheckResourceAttr("opnsense_caddy_handler.test", "upstream_domains.0", "192.0.2.10"),
					resource.TestCheckResourceAttr("opnsense_caddy_layer4_route.test", "description", "tf-acc-second"),
					testAccCheckCaddyfile(
						"reverse_proxy https://192.0.2.10:8080 https://192.0.2.12:8080",
						`header_up X-Tf-Acc "second"`,
						"client_ip 192.0.2.0/24 198.51.100.7",
						"respond 403",
					),
				),
			},
		},
	})
}

// TestAccCaddyResources_267 covers attributes the os-caddy release for 26.1 doesn't have.
func TestAccCaddyResources_267(t *testing.T) {
	caddyPreCheck(t)
	acctest.MinVersionPreCheck(t, "26.7")

	config := func(defer_ bool) string {
		return fmt.Sprintf(`
resource "opnsense_caddy_header" "test" {
  directive = "header"
  name      = "X-Tf-Acc-Response"
  value     = "on"
  defer     = %t
}

resource "opnsense_caddy_basic_auth" "test" {
  username       = "tfacc267"
  password       = "tf-acc-secret"
  hash_algorithm = "argon2id"
}

resource "opnsense_caddy_domain" "test" {
  domain     = "tf-acc-267.example.com"
  protocol   = "http"
  headers    = [opnsense_caddy_header.test.id]
  basic_auth = [opnsense_caddy_basic_auth.test.id]
}
`, defer_)
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair("opnsense_caddy_domain.test", "headers.0", "opnsense_caddy_header.test", "id"),
					resource.TestCheckResourceAttr("opnsense_caddy_basic_auth.test", "hash_algorithm", "argon2id"),
					resource.TestCheckResourceAttr("opnsense_caddy_header.test", "defer", "false"),
				),
			},
			{ResourceName: "opnsense_caddy_domain.test", ImportState: true, ImportStateVerify: true},
			{Config: config(true), Check: resource.TestCheckResourceAttr("opnsense_caddy_header.test", "defer", "true")},
		},
	})
}

func TestAccCaddySettingsResource(t *testing.T) {
	caddyPreCheck(t)

	config := func(grace int, versions, runAs string, httpPort, httpsPort int, logLevel string) string {
		return fmt.Sprintf(`
resource "opnsense_caddy_settings" "test" {
  grace_period  = %d
  http_versions = %s
  run_as        = %q
  http_port     = %d
  https_port    = %d
  log_level     = %q
}

data "opnsense_caddy_settings" "test" {
  depends_on = [opnsense_caddy_settings.test]
}
`, grace, versions, runAs, httpPort, httpsPort, logLevel)
	}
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
			{
				// The www user needs ports 1024 and above.
				Config: config(15, `["h1", "h2", "h3"]`, "www", 18080, 18081, "WARN"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_caddy_settings.test", "grace_period", "15"),
					resource.TestCheckResourceAttr("opnsense_caddy_settings.test", "http_versions.#", "3"),
					resource.TestCheckResourceAttr("opnsense_caddy_settings.test", "run_as", "www"),
					resource.TestCheckResourceAttr("opnsense_caddy_settings.test", "https_port", "18081"),
					// Unset attributes keep the firewall's value.
					resource.TestCheckResourceAttr("opnsense_caddy_settings.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_caddy_settings.test", "log_access_json_keep_days", "10"),
					resource.TestCheckResourceAttr("data.opnsense_caddy_settings.test", "run_as", "www"),
					resource.TestCheckResourceAttr("data.opnsense_caddy_settings.test", "log_level", "WARN"),
				),
			},
			{
				// Back to the plugin defaults.
				Config: config(10, `["h1", "h2"]`, "root", -1, -1, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_caddy_settings.test", "run_as", "root"),
					resource.TestCheckResourceAttr("opnsense_caddy_settings.test", "http_port", "-1"),
					resource.TestCheckResourceAttr("opnsense_caddy_settings.test", "https_port", "-1"),
					resource.TestCheckResourceAttr("opnsense_caddy_settings.test", "log_level", ""),
				),
			},
		},
	})
}

func TestAccCaddySettingsResource_CreateBlocked(t *testing.T) {
	caddyPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_caddy_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}

func TestAccCaddyDataSources_NotFound(t *testing.T) {
	caddyPreCheck(t)

	for _, typ := range []string{
		"opnsense_caddy_domain", "opnsense_caddy_subdomain", "opnsense_caddy_handler", "opnsense_caddy_access_list",
		"opnsense_caddy_basic_auth", "opnsense_caddy_header", "opnsense_caddy_layer4_route", "opnsense_caddy_openvpn_static_key",
	} {
		t.Run(typ, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						Config:      `data "` + typ + `" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
						ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
					},
				},
			})
		})
	}
}
