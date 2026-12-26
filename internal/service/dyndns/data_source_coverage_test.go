package dyndns_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDyndnsAccountDataSource_NotFound(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PluginPreCheck(t, "os-ddclient", "/api/dyndns/settings/get") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:      `data "opnsense_dyndns_account" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
			ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
		}},
	})
}
