package captiveportal_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccCaptiveportalTemplateDataSource(t *testing.T) {
	content := templateZip(t, "<html><body>tf acc ds</body></html>")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: fmt.Sprintf(`
resource "opnsense_captiveportal_template" "test" {
  name           = "tfaccds"
  content_base64 = %q
}

data "opnsense_captiveportal_template" "test" {
  id = opnsense_captiveportal_template.test.id
}
`, content),
			Check: resource.ComposeAggregateTestCheckFunc(
				// content_base64 is left out: the resource keeps the configured zip,
				// the data source returns the zip OPNsense stores.
				resource.TestCheckResourceAttrPair("data.opnsense_captiveportal_template.test", "id", "opnsense_captiveportal_template.test", "id"),
				resource.TestCheckResourceAttrPair("data.opnsense_captiveportal_template.test", "name", "opnsense_captiveportal_template.test", "name"),
				resource.TestCheckResourceAttrPair("data.opnsense_captiveportal_template.test", "file_id", "opnsense_captiveportal_template.test", "file_id"),
			),
		}},
	})
}

func TestAccCaptiveportalTemplateDataSource_NotFound(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:      `data "opnsense_captiveportal_template" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
			ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
		}},
	})
}
