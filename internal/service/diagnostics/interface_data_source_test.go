package diagnostics_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// lo0 exists on every OPNsense install with the same address and flags.
func TestAccDiagnosticsInterfaceDataSources(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
data "opnsense_interface" "lo0" {
  device = "lo0"
}

data "opnsense_interface_all" "all" {}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.opnsense_interface.lo0", "device", "lo0"),
					resource.TestCheckResourceAttr("data.opnsense_interface.lo0", "is_physical", "false"),
					resource.TestCheckResourceAttr("data.opnsense_interface.lo0", "mtu", "16384"),
					resource.TestCheckTypeSetElemAttr("data.opnsense_interface.lo0", "flags.*", "loopback"),
					resource.TestCheckTypeSetElemAttr("data.opnsense_interface.lo0", "flags.*", "up"),
					resource.TestCheckTypeSetElemNestedAttrs("data.opnsense_interface.lo0", "ipv4.*", map[string]string{
						"ipaddr":     "127.0.0.1",
						"subnetbits": "8",
					}),
					resource.TestCheckTypeSetElemNestedAttrs("data.opnsense_interface_all.all", "interfaces.*", map[string]string{
						"device":      "lo0",
						"is_physical": "false",
						"mtu":         "16384",
					}),
				),
			},
		},
	})
}

func TestAccDiagnosticsInterfaceDataSource_NotFound(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `data "opnsense_interface" "test" { device = "tfacc0" }`,
				ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
			},
		},
	})
}
