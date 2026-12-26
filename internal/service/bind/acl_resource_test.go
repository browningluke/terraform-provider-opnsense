package bind_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccBindAclResource(t *testing.T) {
	bindPreCheck(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBindAclConfig(`
  name     = "tf_acc_acl"
  networks = ["192.0.2.0/24"]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_bind_acl.test", "name", "tf_acc_acl"),
					resource.TestCheckResourceAttr("opnsense_bind_acl.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_bind_acl.test", "networks.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_bind_acl.test", "networks.*", "192.0.2.0/24"),
					testAccCheckPair("opnsense_bind_acl", "id", "enabled", "name", "networks.#", "networks.0"),
				),
			},
			{
				ResourceName:      "opnsense_bind_acl.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccBindAclConfig(`
  name     = "tf_acc_acl2"
  enabled  = false
  networks = ["192.0.2.0/24", "2001:db8::/32"]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_bind_acl.test", "name", "tf_acc_acl2"),
					resource.TestCheckResourceAttr("opnsense_bind_acl.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_bind_acl.test", "networks.#", "2"),
					resource.TestCheckTypeSetElemAttr("opnsense_bind_acl.test", "networks.*", "2001:db8::/32"),
					testAccCheckPair("opnsense_bind_acl", "enabled", "name", "networks.#"),
				),
			},
		},
	})
}

func testAccBindAclConfig(body string) string {
	return fmt.Sprintf(`
resource "opnsense_bind_acl" "test" {%s
}

data "opnsense_bind_acl" "test" {
  id = opnsense_bind_acl.test.id
}
`, body)
}
