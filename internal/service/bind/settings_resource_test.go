package bind_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/bind"
	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

var settingsAttrs = []string{
	"id", "enabled", "disable_ipv6", "enable_rpz", "listen_ipv4.#", "listen_ipv6.#", "port", "query_source",
	"query_source_ipv6", "transfer_source", "transfer_source_ipv6", "forwarders.#", "filter_aaaa_ipv4",
	"filter_aaaa_ipv6", "filter_aaaa_acl.#", "log_size", "log_level", "max_cache_size", "recursion.#",
	"allow_transfer.#", "allow_query.#", "dnssec_validation", "hide_hostname", "hide_version", "disable_prefetch",
	"enable_rate_limiting", "rate_limit_count", "rate_limit_except.#", "rndc_algorithm",
}

const (
	testRndcKeyA = "dGVycmFmb3JtLWFjY2VwdGFuY2UtdGVzdC1rZXktYQ=="
	testRndcKeyB = "dGVycmFmb3JtLWFjY2VwdGFuY2UtdGVzdC1rZXktYg=="
)

func testClient() *bind.Controller {
	return &bind.Controller{Api: api.NewClient(api.Options{
		Uri:           os.Getenv("OPNSENSE_URI"),
		APIKey:        os.Getenv("OPNSENSE_API_KEY"),
		APISecret:     os.Getenv("OPNSENSE_API_SECRET"),
		AllowInsecure: os.Getenv("OPNSENSE_ALLOW_INSECURE") == "true",
		MaxBackoff:    30,
		MinBackoff:    1,
		MaxRetries:    4,
	})}
}

// testAccCheckRndcSecret checks the key OPNsense stores, which neither the
// resource nor the data source exposes.
func testAccCheckRndcSecret(want string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		res, err := testClient().GeneralGet(context.Background())
		if err != nil {
			return err
		}
		if res.General.RndcSecret != want {
			return fmt.Errorf("rndcsecret = %q, want %q", res.General.RndcSecret, want)
		}
		return nil
	}
}

// BIND stays disabled. Destroying the singleton only drops it from state, so
// the original settings, RNDC key included, are written back afterwards.
func TestAccBindSettingsResource(t *testing.T) {
	bindPreCheck(t)
	c := testClient()
	ctx := context.Background()
	orig, err := c.GeneralGet(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := c.GeneralSet(ctx, &orig.General); err != nil {
			t.Errorf("restoring BIND settings: %v", err)
		}
		if err := c.Client().ReconfigureService(ctx, "/bind/service/reconfigure"); err != nil {
			t.Errorf("reconfiguring BIND: %v", err)
		}
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_11_0)},
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_bind_settings" "test" {}`,
				ResourceName:       "opnsense_bind_settings.test",
				ImportState:        true,
				ImportStateId:      "bind_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccBindSettingsConfig(`
  enabled              = false
  disable_ipv6         = true
  enable_rpz           = false
  listen_ipv4          = ["127.0.0.1"]
  listen_ipv6          = ["::1"]
  port                 = 53531
  query_source         = "127.0.0.1"
  query_source_ipv6    = "::1"
  transfer_source      = "127.0.0.1"
  transfer_source_ipv6 = "::1"
  forwarders           = ["192.0.2.53"]
  filter_aaaa_ipv4     = true
  filter_aaaa_ipv6     = true
  filter_aaaa_acl      = ["192.0.2.0/24"]
  log_size             = 6
  log_level            = "notice"
  max_cache_size       = 50
  recursion            = [opnsense_bind_acl.test.id]
  allow_transfer       = [opnsense_bind_acl.test.id]
  allow_query          = [opnsense_bind_acl.test.id]
  dnssec_validation    = "auto"
  hide_hostname        = true
  hide_version         = true
  disable_prefetch     = true
  enable_rate_limiting = true
  rate_limit_count     = 50
  rate_limit_except    = ["127.0.0.1"]
  rndc_algorithm       = "hmac-sha512"`, testRndcKeyA, 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "id", "bind_settings"),
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "disable_ipv6", "true"),
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "enable_rpz", "false"),
					resource.TestCheckTypeSetElemAttr("opnsense_bind_settings.test", "listen_ipv4.*", "127.0.0.1"),
					resource.TestCheckTypeSetElemAttr("opnsense_bind_settings.test", "listen_ipv6.*", "::1"),
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "port", "53531"),
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "query_source", "127.0.0.1"),
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "transfer_source_ipv6", "::1"),
					resource.TestCheckTypeSetElemAttr("opnsense_bind_settings.test", "forwarders.*", "192.0.2.53"),
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "filter_aaaa_ipv6", "true"),
					resource.TestCheckTypeSetElemAttr("opnsense_bind_settings.test", "filter_aaaa_acl.*", "192.0.2.0/24"),
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "log_size", "6"),
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "log_level", "notice"),
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "max_cache_size", "50"),
					resource.TestCheckResourceAttrPair("opnsense_bind_settings.test", "recursion.0", "opnsense_bind_acl.test", "id"),
					resource.TestCheckResourceAttrPair("opnsense_bind_settings.test", "allow_query.0", "opnsense_bind_acl.test", "id"),
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "dnssec_validation", "auto"),
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "hide_version", "true"),
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "disable_prefetch", "true"),
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "rate_limit_count", "50"),
					resource.TestCheckTypeSetElemAttr("opnsense_bind_settings.test", "rate_limit_except.*", "127.0.0.1"),
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "rndc_algorithm", "hmac-sha512"),
					resource.TestCheckNoResourceAttr("opnsense_bind_settings.test", "rndc_secret_wo"),
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "rndc_secret_wo_version", "1"),
					testAccCheckRndcSecret(testRndcKeyA),
					testAccCheckPair("opnsense_bind_settings", settingsAttrs...),
					resource.TestCheckNoResourceAttr("data.opnsense_bind_settings.test", "rndc_secret_wo"),
				),
			},
			// A new key without a version bump plans nothing.
			{
				Config:   testAccBindSettingsConfig(`log_size = 6`, testRndcKeyB, 1),
				PlanOnly: true,
			},
			// Unset attributes keep the firewall's values; clearing the ACL
			// references lets the ACL be destroyed.
			{
				Config: testAccBindSettingsConfig(`
  recursion            = []
  allow_transfer       = []
  allow_query          = []
  rate_limit_count     = -1
  query_source         = ""`, testRndcKeyB, 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "log_size", "6"),
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "port", "53531"),
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "recursion.#", "0"),
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "rate_limit_count", "-1"),
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "query_source", ""),
					resource.TestCheckResourceAttr("opnsense_bind_settings.test", "query_source_ipv6", "::1"),
					testAccCheckRndcSecret(testRndcKeyB),
					testAccCheckPair("opnsense_bind_settings", settingsAttrs...),
				),
			},
		},
	})
}

func TestAccBindSettingsResource_CreateBlocked(t *testing.T) {
	bindPreCheck(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:      `resource "opnsense_bind_settings" "test" {}`,
			ExpectError: regexp.MustCompile("Import Required"),
		}},
	})
}

func testAccBindSettingsConfig(body, key string, version int) string {
	return fmt.Sprintf(`
resource "opnsense_bind_acl" "test" {
  name     = "tf_acc_settings"
  networks = ["192.0.2.0/24"]
}

resource "opnsense_bind_settings" "test" {
  %s
  rndc_secret_wo         = %q
  rndc_secret_wo_version = %d
}

data "opnsense_bind_settings" "test" {
  depends_on = [opnsense_bind_settings.test]
}
`, body, key, version)
}
