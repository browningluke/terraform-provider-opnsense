package acmeclient_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAcmeClientActionResource(t *testing.T) {
	acmePreCheck(t)

	const res = "opnsense_acmeclient_action.test"
	pair := func(attr string) resource.TestCheckFunc {
		return resource.TestCheckResourceAttrPair("data.opnsense_acmeclient_action.test", attr, res, attr)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "opnsense_acmeclient_action" "test" {
  name = "tfacc-acme-action"
  type = "configd_restart_gui"
}

data "opnsense_acmeclient_action" "test" {
  id = opnsense_acmeclient_action.test.id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "enabled", "true"),
					resource.TestCheckResourceAttr(res, "description", ""),
					resource.TestCheckResourceAttr(res, "parameters.%", "0"),
					pair("type"), pair("name"), pair("parameters.%"),
				),
			},
			{ResourceName: res, ImportState: true, ImportStateVerify: true},
			{
				Config: `
resource "opnsense_acmeclient_action" "test" {
  name        = "tfacc-acme-action"
  description = "tf-acc updated"
  type        = "configd_upload_sftp"
  parameters = {
    sftp_host        = "192.0.2.20"
    sftp_port        = "2222"
    sftp_user        = "tfacc"
    sftp_remote_path = "/certs"
  }
}

data "opnsense_acmeclient_action" "test" {
  id = opnsense_acmeclient_action.test.id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "type", "configd_upload_sftp"),
					resource.TestCheckResourceAttr(res, "parameters.%", "4"),
					resource.TestCheckResourceAttr(res, "parameters.sftp_port", "2222"),
					pair("parameters.sftp_host"), pair("parameters.%"),
				),
			},
			{ResourceName: res, ImportState: true, ImportStateVerify: true},
			{
				Config: `
resource "opnsense_acmeclient_action" "test" {
  name       = "tfacc-acme-action"
  type       = "configd_generic"
  parameters = { configd_generic_command = "webgui restart" }
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "parameters.%", "1"),
					resource.TestCheckResourceAttr(res, "parameters.configd_generic_command", "webgui restart"),
				),
			},
		},
	})
}
