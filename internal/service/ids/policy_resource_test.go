package ids_test

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/errs"
	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const policyRes = "opnsense_ids_policy.test"

// testAccCheckPolicySearch reads search_policy, the policy grid in the web UI,
// to prove OPNsense stored the policy against the ruleset's file entry.
func testAccCheckPolicySearch(rulesets, actions string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		id := s.RootModule().Resources[policyRes].Primary.ID
		var res struct {
			Rows []map[string]string `json:"rows"`
		}
		_, err := api.Call(testAccIDSController().Client(), context.Background(),
			api.RPCOpts{BaseEndpoint: "/ids/settings/searchPolicy", Method: "GET"}, &res)
		if err != nil {
			return err
		}
		for _, row := range res.Rows {
			if row["uuid"] == id {
				if row["%rulesets"] != rulesets || row["action"] != actions {
					return fmt.Errorf("policy row = %v, want rulesets %q and action %q", row, rulesets, actions)
				}
				return nil
			}
		}
		return fmt.Errorf("policy %s not in search_policy", id)
	}
}

func testAccCheckPolicyDestroyed(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "opnsense_ids_policy" {
			continue
		}
		_, err := testAccIDSController().GetPolicy(context.Background(), rs.Primary.ID)
		if !errors.Is(err, errs.ErrNotFound) {
			return fmt.Errorf("policy %s still exists (err %v)", rs.Primary.ID, err)
		}
	}
	return nil
}

// IDS itself stays disabled; the ruleset is enabled for the test and disabled
// again on destroy.
func TestAccIDSPolicyResource(t *testing.T) {
	const filename = "abuse.ch.sslblacklist.rules"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckPolicyDestroyed,
			testAccCheckRulesetListed(filename, "0"),
		),
		Steps: []resource.TestStep{
			{
				Config: testAccIDSPolicyConfig(filename, `
  rulesets    = [opnsense_ids_ruleset.test.filename]
  actions     = ["alert", "drop"]
  new_action  = "drop"
  priority    = 5
  description = "tfacc-policy"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(policyRes, "enabled", "true"),
					resource.TestCheckResourceAttr(policyRes, "priority", "5"),
					resource.TestCheckResourceAttr(policyRes, "rulesets.#", "1"),
					resource.TestCheckTypeSetElemAttr(policyRes, "rulesets.*", filename),
					resource.TestCheckResourceAttr(policyRes, "actions.#", "2"),
					resource.TestCheckTypeSetElemAttr(policyRes, "actions.*", "drop"),
					resource.TestCheckResourceAttr(policyRes, "content.#", "0"),
					resource.TestCheckResourceAttr(policyRes, "new_action", "drop"),
					resource.TestCheckResourceAttr(policyRes, "description", "tfacc-policy"),
					testAccCheckPolicySearch(filename, "alert,drop"),
					testAccIDSPolicyDataSourcePairs(),
				),
			},
			{
				ResourceName:      policyRes,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Every optional attribute unset: OPNsense's defaults, matching all rules.
				Config: testAccIDSPolicyConfig(filename, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(policyRes, "enabled", "true"),
					resource.TestCheckResourceAttr(policyRes, "priority", "0"),
					resource.TestCheckResourceAttr(policyRes, "rulesets.#", "0"),
					resource.TestCheckResourceAttr(policyRes, "actions.#", "0"),
					resource.TestCheckResourceAttr(policyRes, "new_action", "alert"),
					resource.TestCheckResourceAttr(policyRes, "description", ""),
					testAccCheckPolicySearch("", ""),
					testAccIDSPolicyDataSourcePairs(),
				),
			},
			{
				Config: testAccIDSPolicyConfig(filename, `
  enabled    = false
  rulesets   = [opnsense_ids_ruleset.test.filename]
  new_action = "default"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(policyRes, "enabled", "false"),
					resource.TestCheckResourceAttr(policyRes, "new_action", "default"),
					testAccCheckPolicySearch(filename, ""),
					testAccIDSPolicyDataSourcePairs(),
				),
			},
		},
	})
}

func TestAccIDSPolicyResource_RulesetNotEnabled(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckPolicyDestroyed,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_ids_policy" "test" { rulesets = ["opnsense.test.rules"] }`,
				ExpectError: regexp.MustCompile(`"opnsense\.test\.rules"\s+is\s+not\s+enabled`),
			},
		},
	})
}

func TestAccIDSPolicyDataSource_NotFound(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `data "opnsense_ids_policy" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
				ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
			},
		},
	})
}

func testAccIDSPolicyDataSourcePairs() resource.TestCheckFunc {
	var checks []resource.TestCheckFunc
	for _, a := range []string{"id", "enabled", "priority", "rulesets.#", "rulesets.0", "actions.#", "content.#", "new_action", "description"} {
		checks = append(checks, resource.TestCheckResourceAttrPair("data.opnsense_ids_policy.test", a, policyRes, a))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}

func testAccIDSPolicyConfig(filename, extra string) string {
	return fmt.Sprintf(`
resource "opnsense_ids_ruleset" "test" {
  filename = %q
}

resource "opnsense_ids_policy" "test" {
  %s
}

data "opnsense_ids_policy" "test" {
  id         = opnsense_ids_policy.test.id
  depends_on = [opnsense_ids_policy.test]
}
`, filename, extra)
}
