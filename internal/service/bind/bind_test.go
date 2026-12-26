package bind_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// bindPreCheck skips without TF_ACC, since some tests call the API before
// resource.Test does, and without the os-bind plugin.
func bindPreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-bind", "/api/bind/general/get")
}

// testAccCheckPair compares attributes of the resource and the data source
// named "test" of the given type.
func testAccCheckPair(typ string, attrs ...string) resource.TestCheckFunc {
	checks := make([]resource.TestCheckFunc, len(attrs))
	for i, a := range attrs {
		checks[i] = resource.TestCheckResourceAttrPair("data."+typ+".test", a, typ+".test", a)
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}

func TestAccBindDataSources_NotFound(t *testing.T) {
	bindPreCheck(t)
	for _, typ := range []string{"opnsense_bind_acl", "opnsense_bind_domain", "opnsense_bind_record"} {
		t.Run(typ, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:      fmt.Sprintf(`data %q "test" { id = "00000000-0000-0000-0000-000000000000" }`, typ),
					ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
				}},
			})
		})
	}
}
