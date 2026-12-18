package ipsec_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccIpsecDataSources_NotFound(t *testing.T) {
	for _, typ := range []string{
		"opnsense_ipsec_connection",
		"opnsense_ipsec_auth_local",
		"opnsense_ipsec_auth_remote",
		"opnsense_ipsec_child",
		"opnsense_ipsec_psk",
		"opnsense_ipsec_vti",
		"opnsense_ipsec_pool",
		"opnsense_ipsec_key_pair",
		"opnsense_ipsec_manual_spd",
	} {
		t.Run(typ, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { acctest.AccPreCheck(t) },
				ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						Config:      `data "` + typ + `" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
						ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
					},
				},
			})
		})
	}
}
