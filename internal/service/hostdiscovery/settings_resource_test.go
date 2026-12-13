package hostdiscovery_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccHostdiscoverySettingsResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccHostdiscoverySettingsConfig(-1),
				ExpectError: regexp.MustCompile("Cannot Create Singleton Resource"),
			},
			{
				Config:             testAccHostdiscoverySettingsConfig(-1),
				ResourceName:       "opnsense_hostdiscovery_settings.test",
				ImportState:        true,
				ImportStateId:      "hostdiscovery_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccHostdiscoverySettingsConfig(7200),
				Check:  resource.TestCheckResourceAttr("opnsense_hostdiscovery_settings.test", "expire_ipv4_interval", "7200"),
			},
			{
				Config: testAccHostdiscoverySettingsConfig(-1),
				Check:  resource.TestCheckResourceAttr("opnsense_hostdiscovery_settings.test", "expire_ipv4_interval", "-1"),
			},
		},
	})
}

func testAccHostdiscoverySettingsConfig(expire int) string {
	return fmt.Sprintf(`
resource "opnsense_hostdiscovery_settings" "test" {
  expire_ipv4_interval = %d
}
`, expire)
}
