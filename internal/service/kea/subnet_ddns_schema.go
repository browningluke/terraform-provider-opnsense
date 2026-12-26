package kea

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// subnetDdnsModel holds the dynamic DNS attributes the DHCPv4 and DHCPv6
// subnets share; it is embedded in both resource models.
type subnetDdnsModel struct {
	DdnsForwardZone            types.String `tfsdk:"ddns_forward_zone"`
	DdnsReverseZone            types.String `tfsdk:"ddns_reverse_zone"`
	DdnsQualifyingSuffix       types.String `tfsdk:"ddns_qualifying_suffix"`
	DdnsDnsServer              types.String `tfsdk:"ddns_dns_server"`
	DdnsDnsPort                types.Int64  `tfsdk:"ddns_dns_port"`
	DdnsDomainKeyName          types.String `tfsdk:"ddns_domain_key_name"`
	DdnsDomainKeySecret        types.String `tfsdk:"ddns_domain_key_secret"`
	DdnsDomainKeyAlgorithm     types.String `tfsdk:"ddns_domain_key_algorithm"`
	DdnsOverrideNoUpdate       types.Bool   `tfsdk:"ddns_override_no_update"`
	DdnsOverrideClientUpdate   types.Bool   `tfsdk:"ddns_override_client_update"`
	DdnsUpdateOnRenew          types.Bool   `tfsdk:"ddns_update_on_renew"`
	DdnsConflictResolutionMode types.String `tfsdk:"ddns_conflict_resolution_mode"`
}

// subnetDdnsAttributes adds the dynamic DNS attributes to a subnet schema;
// reverse is the example reverse zone from the family's form help text.
func subnetDdnsAttributes(attrs map[string]schema.Attribute, reverse string) {
	attrs["ddns_forward_zone"] = keaComputedString("DNS zone where DHCP clients should be registered (e.g. `\"home.arpa.\"`).")
	attrs["ddns_reverse_zone"] = keaComputedString("Full reverse DNS zone receiving PTR updates (e.g. `\"" + reverse + "\"`).")
	attrs["ddns_qualifying_suffix"] = keaComputedString("If a DHCP client only sends a hostname in option 81, append this suffix to create an FQDN (e.g. `\"home.arpa.\"`). " +
		"Also used as the domain for static reservations when registration is enabled in local DNS services. " +
		"Static registration is skipped when an upstream DNS server is configured for this subnet.")
	attrs["ddns_dns_server"] = keaComputedString("Authoritative DNS server receiving dynamic updates.")
	attrs["ddns_dns_port"] = keaComputedInt64("Port of the authoritative DNS server receiving dynamic updates. `-1` uses the default.",
		int64validator.Any(int64validator.OneOf(-1), int64validator.Between(1, 65535)))
	attrs["ddns_domain_key_name"] = keaComputedString("TSIG key name used for secure DNS updates.")
	attrs["ddns_domain_key_secret"] = schema.StringAttribute{
		MarkdownDescription: "Base64 encoded TSIG key secret.",
		Optional:            true,
		Computed:            true,
		Sensitive:           true,
		PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
	}
	attrs["ddns_domain_key_algorithm"] = keaComputedString("Algorithm used for TSIG authentication with the DNS server: `hmac-md5`, `hmac-sha1`, `hmac-sha224`, `hmac-sha256`, `hmac-sha384`, `hmac-sha512`, or `\"\"`.",
		stringvalidator.OneOf("", "hmac-md5", "hmac-sha1", "hmac-sha224", "hmac-sha256", "hmac-sha384", "hmac-sha512"))
	attrs["ddns_override_no_update"] = keaComputedBool("Ignores the client's wishes for no DDNS updates to be performed.")
	attrs["ddns_override_client_update"] = keaComputedBool("Ignores the client's delegation requests. Causes Kea to perform Dynamic DNS updates even though the client indicated its intention to perform the updates itself.")
	attrs["ddns_update_on_renew"] = keaComputedBool("Instructs the server to always update the DNS information when a lease is renewed, even if its DNS information has not changed. " +
		"This allows Kea to self-heal if it was previously unable to add DNS entries or they were somehow lost by the DNS server. " +
		"May impact performance, especially for servers with numerous clients that renew often.")
	attrs["ddns_conflict_resolution_mode"] = keaComputedString("Controls how DDNS conflicts with DHCID records are handled: `no-check-with-dhcid`, `check-exists-with-dhcid`, `no-check-without-dhcid`, "+
		"or `\"\"` for the default, which enforces client ownership via DHCID.",
		stringvalidator.OneOf("", "no-check-with-dhcid", "check-exists-with-dhcid", "no-check-without-dhcid"))
}

// subnetDdnsAttributeNames lists the attributes subnetDdnsAttributes adds.
var subnetDdnsAttributeNames = []string{"ddns_forward_zone", "ddns_reverse_zone", "ddns_qualifying_suffix", "ddns_dns_server", "ddns_dns_port",
	"ddns_domain_key_name", "ddns_domain_key_secret", "ddns_domain_key_algorithm", "ddns_override_no_update", "ddns_override_client_update",
	"ddns_update_on_renew", "ddns_conflict_resolution_mode"}

func subnetDdnsNull() subnetDdnsModel {
	return subnetDdnsModel{
		DdnsForwardZone: types.StringNull(), DdnsReverseZone: types.StringNull(), DdnsQualifyingSuffix: types.StringNull(),
		DdnsDnsServer: types.StringNull(), DdnsDnsPort: types.Int64Null(), DdnsDomainKeyName: types.StringNull(),
		DdnsDomainKeySecret: types.StringNull(), DdnsDomainKeyAlgorithm: types.StringNull(), DdnsOverrideNoUpdate: types.BoolNull(),
		DdnsOverrideClientUpdate: types.BoolNull(), DdnsUpdateOnRenew: types.BoolNull(), DdnsConflictResolutionMode: types.StringNull(),
	}
}
