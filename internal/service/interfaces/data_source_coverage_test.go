package interfaces_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccInterfacesDataSources_NotFound(t *testing.T) {
	for _, typ := range []string{
		"opnsense_interfaces_bridge", "opnsense_interfaces_gif", "opnsense_interfaces_gre",
		"opnsense_interfaces_loopback", "opnsense_interfaces_neighbor", "opnsense_interfaces_vxlan",
	} {
		t.Run(typ, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { acctest.AccPreCheck(t) },
				ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:      `data "` + typ + `" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
					ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
				}},
			})
		})
	}
}
