package firewall_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// dsCovPairs pairs id, attrs and every attribute in the data source's state
// (which covers set elements) with the resource.
func dsCovPairs(typ string, attrs ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		d := "data." + typ + ".test"
		ds, ok := s.RootModule().Resources[d]
		if !ok {
			return fmt.Errorf("%s not found in state", d)
		}
		keys := append([]string{"id"}, attrs...)
		for k := range ds.Primary.Attributes {
			if k != "%" {
				keys = append(keys, k)
			}
		}
		var checks []resource.TestCheckFunc
		for _, k := range keys {
			checks = append(checks, resource.TestCheckResourceAttrPair(d, k, typ+".test", k))
		}
		return resource.ComposeAggregateTestCheckFunc(checks...)(s)
	}
}

func TestAccFirewallGroupDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: `
resource "opnsense_firewall_group" "test" {
  name        = "tfaccdsgrp"
  members     = ["wan", "lo0"]
  no_group    = true
  sequence    = 7
  description = "tf acc ds"
}

data "opnsense_firewall_group" "test" {
  id = opnsense_firewall_group.test.id
}
`,
			Check: dsCovPairs("opnsense_firewall_group", "name", "members.#", "no_group", "sequence", "description"),
		}},
	})
}

func TestAccFirewallNptDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: `
resource "opnsense_firewall_category" "test" {
  name = "tf-acc-ds-npt"
}

resource "opnsense_firewall_nat_npt" "test" {
  enabled         = false
  log             = true
  sequence        = 11
  interface       = "wan"
  internal_prefix = "fd00:2::/64"
  external_prefix = "2001:db8:3::/64"
  categories      = [opnsense_firewall_category.test.id]
  description     = "tf acc ds"
}

data "opnsense_firewall_nat_npt" "test" {
  id = opnsense_firewall_nat_npt.test.id
}
`,
			Check: dsCovPairs("opnsense_firewall_nat_npt", "enabled", "log", "sequence", "interface", "internal_prefix",
				"external_prefix", "track_interface", "categories.#", "description"),
		}},
	})
}

func TestAccFirewallDataSources_NotFound(t *testing.T) {
	for _, typ := range []string{"opnsense_firewall_group", "opnsense_firewall_nat_npt"} {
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
