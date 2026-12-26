package routing_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccRoutingGatewayGroupDataSource_NotFound(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.MinVersionPreCheck(t, "26.7") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:      `data "opnsense_gateway_group" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
			ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
		}},
	})
}
