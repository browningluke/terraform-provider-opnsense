package wireguard_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// Changing keepers must replace both resources and generate new key material.
func TestAccWireguardKeysResource_Keepers(t *testing.T) {
	config := func(rev string) string {
		return `
resource "opnsense_wireguard_key_pair" "test" {
  keepers = { rev = "` + rev + `" }
}

resource "opnsense_wireguard_psk" "test" {
  keepers = { rev = "` + rev + `" }
}
`
	}
	privateKey := statecheck.CompareValue(compare.ValuesDiffer())
	publicKey := statecheck.CompareValue(compare.ValuesDiffer())
	psk := statecheck.CompareValue(compare.ValuesDiffer())
	// Each step needs its own AddStateValue calls: one registers one value.
	checks := func() []statecheck.StateCheck {
		return []statecheck.StateCheck{
			privateKey.AddStateValue("opnsense_wireguard_key_pair.test", tfjsonpath.New("private_key")),
			publicKey.AddStateValue("opnsense_wireguard_key_pair.test", tfjsonpath.New("public_key")),
			psk.AddStateValue("opnsense_wireguard_psk.test", tfjsonpath.New("psk")),
		}
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config("1"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr("opnsense_wireguard_key_pair.test", "private_key", base64Key),
					resource.TestMatchResourceAttr("opnsense_wireguard_psk.test", "psk", base64Key),
				),
				ConfigStateChecks: checks(),
			},
			{
				Config: config("2"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("opnsense_wireguard_key_pair.test", plancheck.ResourceActionReplace),
					plancheck.ExpectResourceAction("opnsense_wireguard_psk.test", plancheck.ResourceActionReplace),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr("opnsense_wireguard_key_pair.test", "private_key", base64Key),
					resource.TestMatchResourceAttr("opnsense_wireguard_psk.test", "psk", base64Key),
				),
				ConfigStateChecks: checks(),
			},
		},
	})
}
