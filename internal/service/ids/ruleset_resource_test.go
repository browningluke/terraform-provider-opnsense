package ids_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/ids"
	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func testAccIDSController() *ids.Controller {
	return &ids.Controller{Api: api.NewClient(api.Options{
		Uri:           os.Getenv("OPNSENSE_URI"),
		APIKey:        os.Getenv("OPNSENSE_API_KEY"),
		APISecret:     os.Getenv("OPNSENSE_API_SECRET"),
		AllowInsecure: true,
		MaxRetries:    4,
		MinBackoff:    1,
		MaxBackoff:    30,
	})}
}

// testAccCheckRulesetListed reads list_rulesets, the list behind the web UI's
// Download tab, to prove OPNsense stored the enabled flag.
func testAccCheckRulesetListed(filename, enabled string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		var res struct {
			Rows []ids.Ruleset `json:"rows"`
		}
		_, err := api.Call(testAccIDSController().Client(), context.Background(), api.RPCOpts{
			BaseEndpoint:    "/ids/settings/listRulesets",
			Method:          "GET",
			QueryParameters: map[string]string{"rowCount": "-1"},
		}, &res)
		if err != nil {
			return err
		}
		for _, r := range res.Rows {
			if r.Filename == filename {
				if r.Enabled != enabled {
					return fmt.Errorf("ruleset %s enabled = %q, want %q", filename, r.Enabled, enabled)
				}
				return nil
			}
		}
		return fmt.Errorf("ruleset %s not listed", filename)
	}
}

// IDS itself stays disabled, so enabling a ruleset downloads nothing.
func TestAccIDSRulesetResource(t *testing.T) {
	const filename = "abuse.ch.feodotracker.rules"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		// Destroy disables the ruleset again.
		CheckDestroy: testAccCheckRulesetListed(filename, "0"),
		Steps: []resource.TestStep{
			{
				Config: testAccIDSRulesetConfig(filename, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_ids_ruleset.test", "id", filename),
					resource.TestCheckResourceAttr("opnsense_ids_ruleset.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_ids_ruleset.test", "description", "abuse.ch/Feodo Tracker"),
					resource.TestCheckResourceAttrSet("opnsense_ids_ruleset.test", "documentation_url"),
					testAccCheckRulesetListed(filename, "1"),
					testAccIDSRulesetDataSourcePairs(),
				),
			},
			{
				ResourceName:      "opnsense_ids_ruleset.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccIDSRulesetConfig(filename, "enabled = false"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_ids_ruleset.test", "enabled", "false"),
					testAccCheckRulesetListed(filename, "0"),
					testAccIDSRulesetDataSourcePairs(),
				),
			},
			{
				Config: testAccIDSRulesetConfig(filename, "enabled = true"),
				Check:  testAccCheckRulesetListed(filename, "1"),
			},
		},
	})
}

func TestAccIDSRulesetResource_UnknownFilename(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_ids_ruleset" "test" { filename = "tfacc-missing.rules" }`,
				ExpectError: regexp.MustCompile(`unknown\s+file\s+name`),
			},
		},
	})
}

func TestAccIDSRulesetDataSource_NotFound(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `data "opnsense_ids_ruleset" "test" { id = "tfacc-missing.rules" }`,
				ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
			},
		},
	})
}

func testAccIDSRulesetDataSourcePairs() resource.TestCheckFunc {
	var checks []resource.TestCheckFunc
	for _, a := range []string{"id", "filename", "enabled", "description", "documentation_url"} {
		checks = append(checks, resource.TestCheckResourceAttrPair("data.opnsense_ids_ruleset.test", a, "opnsense_ids_ruleset.test", a))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}

func testAccIDSRulesetConfig(filename, extra string) string {
	return fmt.Sprintf(`
resource "opnsense_ids_ruleset" "test" {
  filename = %q
  %s
}

data "opnsense_ids_ruleset" "test" {
  id         = opnsense_ids_ruleset.test.id
  depends_on = [opnsense_ids_ruleset.test]
}
`, filename, extra)
}
