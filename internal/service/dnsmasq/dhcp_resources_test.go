package dnsmasq_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The CI VM only has `wan` (10.0.2.0/24 via QEMU user networking), so ranges
// and options are bound to wan with addresses from that subnet.

func TestAccDnsmasqRangeResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "opnsense_dnsmasq_range" "test" {
  interface     = "wan"
  start_address = "10.0.2.100"
  end_address   = "10.0.2.150"
  lease_time    = 4000
  description   = "tfacc dynamic range"
}

data "opnsense_dnsmasq_range" "test" {
  id = opnsense_dnsmasq_range.test.id
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("opnsense_dnsmasq_range.test", "id"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_range.test", "interface", "wan"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_range.test", "lease_time", "4000"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_range.test", "domain_type", "range"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_range.test", "mode.#", "0"),
					resource.TestCheckNoResourceAttr("opnsense_dnsmasq_range.test", "prefix_length"),
					resource.TestCheckResourceAttrPair("data.opnsense_dnsmasq_range.test", "interface", "opnsense_dnsmasq_range.test", "interface"),
					resource.TestCheckResourceAttrPair("data.opnsense_dnsmasq_range.test", "start_address", "opnsense_dnsmasq_range.test", "start_address"),
					resource.TestCheckResourceAttrPair("data.opnsense_dnsmasq_range.test", "end_address", "opnsense_dnsmasq_range.test", "end_address"),
					resource.TestCheckResourceAttrPair("data.opnsense_dnsmasq_range.test", "lease_time", "opnsense_dnsmasq_range.test", "lease_time"),
					resource.TestCheckResourceAttrPair("data.opnsense_dnsmasq_range.test", "description", "opnsense_dnsmasq_range.test", "description"),
					resource.TestCheckResourceAttrPair("data.opnsense_dnsmasq_range.test", "domain_type", "opnsense_dnsmasq_range.test", "domain_type"),
					resource.TestCheckNoResourceAttr("data.opnsense_dnsmasq_range.test", "prefix_length"),
				),
			},
			{
				ResourceName:      "opnsense_dnsmasq_range.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Reservation-only range, as used for infrastructure VLANs.
				Config: `
resource "opnsense_dnsmasq_range" "test" {
  interface     = "wan"
  start_address = "10.0.2.0"
  mode          = ["static"]
  domain_type   = "interface"
  domain        = "tfacc.internal"
  description   = "tfacc reservation-only"
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckTypeSetElemAttr("opnsense_dnsmasq_range.test", "mode.*", "static"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_range.test", "end_address", ""),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_range.test", "domain_type", "interface"),
					resource.TestCheckNoResourceAttr("opnsense_dnsmasq_range.test", "lease_time"),
				),
			},
		},
	})
}

func TestAccDnsmasqOptionResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "opnsense_dnsmasq_option" "test" {
  option      = "6"
  interface   = "wan"
  value       = "10.0.2.15"
  description = "tfacc dns option"
}

data "opnsense_dnsmasq_option" "test" {
  id = opnsense_dnsmasq_option.test.id
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("opnsense_dnsmasq_option.test", "id"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_option.test", "type", "set"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_option.test", "option", "6"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_option.test", "force", "false"),
					resource.TestCheckResourceAttrPair("data.opnsense_dnsmasq_option.test", "option", "opnsense_dnsmasq_option.test", "option"),
					resource.TestCheckResourceAttrPair("data.opnsense_dnsmasq_option.test", "interface", "opnsense_dnsmasq_option.test", "interface"),
					resource.TestCheckResourceAttrPair("data.opnsense_dnsmasq_option.test", "value", "opnsense_dnsmasq_option.test", "value"),
					resource.TestCheckResourceAttrPair("data.opnsense_dnsmasq_option.test", "type", "opnsense_dnsmasq_option.test", "type"),
					resource.TestCheckResourceAttrPair("data.opnsense_dnsmasq_option.test", "force", "opnsense_dnsmasq_option.test", "force"),
					resource.TestCheckResourceAttrPair("data.opnsense_dnsmasq_option.test", "description", "opnsense_dnsmasq_option.test", "description"),
				),
			},
			{
				ResourceName:      "opnsense_dnsmasq_option.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: `
resource "opnsense_dnsmasq_option" "test" {
  option      = "42"
  interface   = "wan"
  value       = "10.0.2.15,10.0.2.2"
  force       = true
  description = "tfacc ntp option"
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_dnsmasq_option.test", "option", "42"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_option.test", "value", "10.0.2.15,10.0.2.2"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_option.test", "force", "true"),
				),
			},
		},
	})
}

const dnsmasqSettingsBase = `
resource "opnsense_dnsmasq_settings" "this" {
  enabled    = true
  interfaces = ["wan"]
  %s
}`

func TestAccDnsmasqSettingsResource(t *testing.T) {
	r, ds := "opnsense_dnsmasq_settings.this", "data.opnsense_dnsmasq_settings.this"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_dnsmasq_settings" "this" {}`,
				ResourceName:       r,
				ImportState:        true,
				ImportStateId:      "dnsmasq_settings",
				ImportStatePersist: true,
			},
			{
				Config: fmt.Sprintf(dnsmasqSettingsBase, `dns = {
    port       = 0
    cache_size = 500
  }
  dhcp = {
    log_dhcp = true
  }`) + `

data "opnsense_dnsmasq_settings" "this" {
  depends_on = [opnsense_dnsmasq_settings.this]
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "id", "dnsmasq_settings"),
					resource.TestCheckResourceAttr(r, "enabled", "true"),
					resource.TestCheckResourceAttr(r, "dns.port", "0"),
					resource.TestCheckResourceAttr(r, "dns.cache_size", "500"),
					resource.TestCheckResourceAttr(r, "dns.no_ident", "true"),
					resource.TestCheckResourceAttr(r, "dhcp.log_dhcp", "true"),
					resource.TestCheckResourceAttr(r, "dhcp.host_ping", "true"),
					resource.TestCheckResourceAttr(r, "dns_query_forwarding.add_mac", ""),
					resource.TestCheckResourceAttr(r, "legacy.prefer_dhcp", "false"),
					resource.TestCheckResourceAttrPair(ds, "id", r, "id"),
					resource.TestCheckResourceAttrPair(ds, "enabled", r, "enabled"),
					resource.TestCheckResourceAttrPair(ds, "interfaces.#", r, "interfaces.#"),
					resource.TestCheckResourceAttrPair(ds, "dns.port", r, "dns.port"),
					resource.TestCheckResourceAttrPair(ds, "dns.cache_size", r, "dns.cache_size"),
					resource.TestCheckResourceAttrPair(ds, "dns.no_ident", r, "dns.no_ident"),
					resource.TestCheckResourceAttrPair(ds, "dhcp.log_dhcp", r, "dhcp.log_dhcp"),
					resource.TestCheckResourceAttrPair(ds, "dns_query_forwarding.add_mac", r, "dns_query_forwarding.add_mac"),
					resource.TestCheckResourceAttrPair(ds, "legacy.prefer_dhcp", r, "legacy.prefer_dhcp"),
				),
			},
			{
				// Omitted groups and attributes go back to their defaults; unset integers go back to "".
				Config: fmt.Sprintf(dnsmasqSettingsBase, `strict_interface_binding = false
  dns = {
    port = 0
  }`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "strict_interface_binding", "false"),
					resource.TestCheckResourceAttr(r, "dhcp.log_dhcp", "false"),
					resource.TestCheckNoResourceAttr(r, "dns.cache_size"),
					resource.TestCheckResourceAttr(r, "dns.no_ident", "true"),
				),
			},
		},
	})
}

func TestAccDnsmasqSettingsResource_CreateBlocked(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:      `resource "opnsense_dnsmasq_settings" "this" {}`,
			ExpectError: regexp.MustCompile("Import Required"),
		}},
	})
}
