package diagnostics_test

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const logTemplateRes = "opnsense_firewall_log_template.test"

// logTemplateRow returns the template as the live view page lists it
// (diagnostics/lvtemplate/search_item), or nil when it is gone.
func logTemplateRow(id string) (map[string]any, error) {
	req, err := http.NewRequest("GET", os.Getenv("OPNSENSE_URI")+"/api/diagnostics/lvtemplate/search_item", nil)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(os.Getenv("OPNSENSE_API_KEY"), os.Getenv("OPNSENSE_API_SECRET"))
	client := &http.Client{Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: os.Getenv("OPNSENSE_ALLOW_INSECURE") == "true"},
	}}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var out struct {
		Rows []map[string]any `json:"rows"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	for _, r := range out.Rows {
		if r["uuid"] == id {
			return r, nil
		}
	}
	return nil, nil
}

// testAccCheckLogTemplateListed checks what the live view loads: the filters
// joined by commas (the client sends them sorted) and the or flag.
func testAccCheckLogTemplateListed(name, or, filters string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		row, err := logTemplateRow(s.RootModule().Resources[logTemplateRes].Primary.ID)
		if err != nil {
			return err
		}
		if row == nil || row["name"] != name || row["or"] != or || row["filters"] != filters {
			return fmt.Errorf("live view template = %v, want name %q, or %q, filters %q", row, name, or, filters)
		}
		return nil
	}
}

func testAccCheckLogTemplateDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "opnsense_firewall_log_template" {
			continue
		}
		if row, err := logTemplateRow(rs.Primary.ID); err != nil || row != nil {
			return fmt.Errorf("template %s still listed (%v, %v)", rs.Primary.ID, row, err)
		}
	}
	return nil
}

func TestAccFirewallLogTemplateResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckLogTemplateDestroy,
		Steps: []resource.TestStep{
			{
				Config:      testAccFirewallLogTemplateConfig("tfacc-log-template", ``, `"action=block,dstport=443"`),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`without a comma`),
			},
			{
				Config: testAccFirewallLogTemplateConfig("tfacc-log-template", ``, `"action=block", "src or dst~192.0.2.1"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(logTemplateRes, "id"),
					resource.TestCheckResourceAttr(logTemplateRes, "name", "tfacc-log-template"),
					resource.TestCheckResourceAttr(logTemplateRes, "match_any", "false"),
					resource.TestCheckResourceAttr(logTemplateRes, "filters.#", "2"),
					resource.TestCheckTypeSetElemAttr(logTemplateRes, "filters.*", "src or dst~192.0.2.1"),
					testAccCheckLogTemplateListed("tfacc-log-template", "0", "action=block,src or dst~192.0.2.1"),
					pairLogTemplateDataSource(),
				),
			},
			{
				ResourceName:      logTemplateRes,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccFirewallLogTemplateConfig("tfacc-log-template-2", `match_any = true`, `"interface=vtnet0", "dstport!=443", "action=pass"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(logTemplateRes, "name", "tfacc-log-template-2"),
					resource.TestCheckResourceAttr(logTemplateRes, "match_any", "true"),
					resource.TestCheckResourceAttr(logTemplateRes, "filters.#", "3"),
					resource.TestCheckTypeSetElemAttr(logTemplateRes, "filters.*", "dstport!=443"),
					testAccCheckLogTemplateListed("tfacc-log-template-2", "1", "action=pass,dstport!=443,interface=vtnet0"),
					pairLogTemplateDataSource(),
				),
			},
			{
				ResourceName:      logTemplateRes,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccFirewallLogTemplateDataSource_NotFound(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
data "opnsense_firewall_log_template" "test" {
  id = "00000000-0000-0000-0000-000000000000"
}
`,
				ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
			},
		},
	})
}

func pairLogTemplateDataSource() resource.TestCheckFunc {
	var checks []resource.TestCheckFunc
	for _, a := range []string{"id", "name", "match_any", "filters.#"} {
		checks = append(checks, resource.TestCheckResourceAttrPair("data.opnsense_firewall_log_template.test", a, logTemplateRes, a))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}

func testAccFirewallLogTemplateConfig(name, extra, filters string) string {
	return fmt.Sprintf(`
resource "opnsense_firewall_log_template" "test" {
  name    = %q
  filters = [%s]
  %s
}

data "opnsense_firewall_log_template" "test" {
  id = opnsense_firewall_log_template.test.id
}
`, name, filters, extra)
}
