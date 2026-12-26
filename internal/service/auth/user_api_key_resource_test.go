package auth_test

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const apiKeyRes = "opnsense_auth_user_api_key.test"

// apiKeyStatus calls an endpoint the test users' privilege allows with the
// given key and secret: 200 means the key authenticates, 401 that it doesn't.
func apiKeyStatus(key, secret string) (int, error) {
	req, err := http.NewRequest(http.MethodGet, strings.TrimSuffix(os.Getenv("OPNSENSE_URI"), "/")+"/api/diagnostics/interface/get_arp", nil)
	if err != nil {
		return 0, err
	}
	req.SetBasicAuth(key, secret)
	c := &http.Client{Timeout: 30 * time.Second, Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: os.Getenv("OPNSENSE_ALLOW_INSECURE") == "true"}, //nolint:gosec // test VMs use self-signed certs
	}}
	resp, err := c.Do(req)
	if err != nil {
		return 0, err
	}
	resp.Body.Close()
	return resp.StatusCode, nil
}

func checkApiKeyStatus(key, secret string, want int) error {
	got, err := apiKeyStatus(key, secret)
	if err != nil {
		return err
	}
	if got != want {
		return fmt.Errorf("API call with key %.8s...: HTTP %d, want %d", key, got, want)
	}
	return nil
}

// testAccCheckUserApiKeyWorks checks that the key and secret in state
// authenticate, and saves them in creds for later steps.
func testAccCheckUserApiKeyWorks(creds *[2]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		a := s.RootModule().Resources[apiKeyRes].Primary.Attributes
		creds[0], creds[1] = a["key"], a["secret"]
		return checkApiKeyStatus(creds[0], creds[1], http.StatusOK)
	}
}

func TestAccAuthUserApiKeyResource(t *testing.T) {
	var first, second [2]string
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             func(*terraform.State) error { return checkApiKeyStatus(second[0], second[1], http.StatusUnauthorized) },
		Steps: []resource.TestStep{
			{
				Config: testAccAuthUserApiKeyConfig("a"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(apiKeyRes, "username", "tfacc-apikey-a"),
					resource.TestCheckResourceAttrSet(apiKeyRes, "key"),
					resource.TestCheckResourceAttrSet(apiKeyRes, "secret"),
					resource.TestCheckResourceAttrSet(apiKeyRes, "id"),
					resource.TestCheckResourceAttrPair("data."+apiKeyRes, "id", apiKeyRes, "id"),
					resource.TestCheckResourceAttrPair("data."+apiKeyRes, "username", apiKeyRes, "username"),
					resource.TestCheckResourceAttrPair("data."+apiKeyRes, "key", apiKeyRes, "key"),
					resource.TestCheckNoResourceAttr("data."+apiKeyRes, "secret"),
					testAccCheckUserApiKeyWorks(&first),
				),
			},
			{
				ResourceName:      apiKeyRes,
				ImportState:       true,
				ImportStateVerify: true,
				// OPNsense returns the secret only at creation.
				ImportStateVerifyIgnore: []string{"secret"},
			},
			{
				// Moving the key to another user replaces it; the old key stops
				// working while its user still exists.
				Config: testAccAuthUserApiKeyConfig("b"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(apiKeyRes, plancheck.ResourceActionDestroyBeforeCreate)},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(apiKeyRes, "username", "tfacc-apikey-b"),
					testAccCheckUserApiKeyWorks(&second),
					func(*terraform.State) error { return checkApiKeyStatus(first[0], first[1], http.StatusUnauthorized) },
				),
			},
		},
	})
}

func testAccAuthUserApiKeyConfig(user string) string {
	return fmt.Sprintf(`
resource "opnsense_auth_user" "a" {
  name       = "tfacc-apikey-a"
  privileges = ["page-diagnostics-arptable"]
}

resource "opnsense_auth_user" "b" {
  name       = "tfacc-apikey-b"
  privileges = ["page-diagnostics-arptable"]
}

resource "opnsense_auth_user_api_key" "test" {
  username = opnsense_auth_user.%s.name
}

data "opnsense_auth_user_api_key" "test" {
  id = opnsense_auth_user_api_key.test.id
}
`, user)
}
