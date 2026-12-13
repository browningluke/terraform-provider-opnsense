package kea

import (
	"context"
	"regexp"

	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// subnetDdnsModel holds the dynamic DNS attributes shared by the DHCPv4 and
// DHCPv6 subnets. The TSIG secret is write-only and lives in the resource
// models (ddns_domain_key_secret_wo).
type subnetDdnsModel struct {
	DdnsForwardZone            types.String `tfsdk:"ddns_forward_zone"`
	DdnsReverseZone            types.String `tfsdk:"ddns_reverse_zone"`
	DdnsQualifyingSuffix       types.String `tfsdk:"ddns_qualifying_suffix"`
	DdnsDnsServer              types.String `tfsdk:"ddns_dns_server"`
	DdnsDnsPort                types.Int64  `tfsdk:"ddns_dns_port"`
	DdnsDomainKeyName          types.String `tfsdk:"ddns_domain_key_name"`
	DdnsDomainKeyAlgorithm     types.String `tfsdk:"ddns_domain_key_algorithm"`
	DdnsOverrideNoUpdate       types.Bool   `tfsdk:"ddns_override_no_update"`
	DdnsOverrideClientUpdate   types.Bool   `tfsdk:"ddns_override_client_update"`
	DdnsUpdateOnRenew          types.Bool   `tfsdk:"ddns_update_on_renew"`
	DdnsConflictResolutionMode types.String `tfsdk:"ddns_conflict_resolution_mode"`
}

// subnetDdnsSecretModel holds the write-only TSIG secret of a subnet resource.
type subnetDdnsSecretModel struct {
	DdnsDomainKeySecretWo        types.String `tfsdk:"ddns_domain_key_secret_wo"`
	DdnsDomainKeySecretWoVersion types.Int64  `tfsdk:"ddns_domain_key_secret_wo_version"`
}

// subnetDdnsFields is the API representation of subnetDdnsModel; it is
// copied to and from kea.SubnetV4 / kea.SubnetV6.
type subnetDdnsFields struct {
	ForwardZone, ReverseZone, QualifyingSuffix, DnsServer, DnsPort, KeyName,
	KeyAlgorithm, OverrideNoUpdate, OverrideClientUpdate, UpdateOnRenew, ConflictResolutionMode string
}

func (m subnetDdnsModel) toFields() subnetDdnsFields {
	return subnetDdnsFields{
		ForwardZone:            m.DdnsForwardZone.ValueString(),
		ReverseZone:            m.DdnsReverseZone.ValueString(),
		QualifyingSuffix:       m.DdnsQualifyingSuffix.ValueString(),
		DnsServer:              m.DdnsDnsServer.ValueString(),
		DnsPort:                int64OrUnset(m.DdnsDnsPort),
		KeyName:                m.DdnsDomainKeyName.ValueString(),
		KeyAlgorithm:           m.DdnsDomainKeyAlgorithm.ValueString(),
		OverrideNoUpdate:       tools.BoolToString(m.DdnsOverrideNoUpdate.ValueBool()),
		OverrideClientUpdate:   tools.BoolToString(m.DdnsOverrideClientUpdate.ValueBool()),
		UpdateOnRenew:          tools.BoolToString(m.DdnsUpdateOnRenew.ValueBool()),
		ConflictResolutionMode: m.DdnsConflictResolutionMode.ValueString(),
	}
}

func (f subnetDdnsFields) toModel() subnetDdnsModel {
	return subnetDdnsModel{
		DdnsForwardZone:            types.StringValue(f.ForwardZone),
		DdnsReverseZone:            types.StringValue(f.ReverseZone),
		DdnsQualifyingSuffix:       types.StringValue(f.QualifyingSuffix),
		DdnsDnsServer:              types.StringValue(f.DnsServer),
		DdnsDnsPort:                types.Int64Value(tools.StringToInt64(f.DnsPort)),
		DdnsDomainKeyName:          types.StringValue(f.KeyName),
		DdnsDomainKeyAlgorithm:     types.StringValue(f.KeyAlgorithm),
		DdnsOverrideNoUpdate:       types.BoolValue(tools.StringToBool(f.OverrideNoUpdate)),
		DdnsOverrideClientUpdate:   types.BoolValue(tools.StringToBool(f.OverrideClientUpdate)),
		DdnsUpdateOnRenew:          types.BoolValue(tools.StringToBool(f.UpdateOnRenew)),
		DdnsConflictResolutionMode: types.StringValue(f.ConflictResolutionMode),
	}
}

// subnetDdnsSecret decides which TSIG secret to send. The secret is a plain
// Base64 field, so an empty write would clear it: unless the write-only
// version changed (or this is a create), the current secret is sent back.
func subnetDdnsSecret(ctx context.Context, config tfsdk.Config, plan, state *subnetDdnsSecretModel, current string) (string, diag.Diagnostics) {
	if state != nil && plan.DdnsDomainKeySecretWoVersion.Equal(state.DdnsDomainKeySecretWoVersion) {
		return current, nil
	}
	var secret types.String
	diags := config.GetAttribute(ctx, path.Root("ddns_domain_key_secret_wo"), &secret)
	if secret.IsNull() || secret.IsUnknown() {
		return "", diags
	}
	return secret.ValueString(), diags
}

func subnetDdnsResourceAttributes() map[string]schema.Attribute {
	optionalString := func(description string) schema.StringAttribute {
		return schema.StringAttribute{
			MarkdownDescription: description + " When unset, Terraform keeps the value configured in OPNsense; a new subnet gets `\"\"`.",
			Optional:            true,
			Computed:            true,
			PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		}
	}
	optionalBool := func(description string) schema.BoolAttribute {
		return schema.BoolAttribute{
			MarkdownDescription: description + " When unset, Terraform keeps the value configured in OPNsense; a new subnet gets `false`.",
			Optional:            true,
			Computed:            true,
			PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
		}
	}
	return map[string]schema.Attribute{
		"ddns_forward_zone":      optionalString("Forward DNS zone that Kea sends dynamic DNS updates to for this subnet (e.g. `\"lan.example.com\"`). Must be set together with `ddns_dns_server`."),
		"ddns_reverse_zone":      optionalString("Reverse DNS zone that Kea sends PTR updates to for this subnet (e.g. `\"1.168.192.in-addr.arpa\"`). Leave empty to skip reverse updates."),
		"ddns_qualifying_suffix": optionalString("Suffix appended to partial client hostnames to build the fully qualified name used in DNS updates."),
		"ddns_dns_server":        optionalString("IP address of the authoritative DNS server that receives the dynamic DNS updates. Must be set together with `ddns_forward_zone`."),
		"ddns_dns_port": schema.Int64Attribute{
			MarkdownDescription: "Port of the DNS server that receives the dynamic DNS updates. Set to `-1` to use the default port (53). When unset, Terraform keeps the value configured in OPNsense; a new subnet gets `-1`.",
			Optional:            true,
			Computed:            true,

			PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
		},
		"ddns_domain_key_name": optionalString("Name of the TSIG key used to sign the dynamic DNS updates. Must be set together with `ddns_domain_key_secret_wo`."),
		"ddns_domain_key_secret_wo": schema.StringAttribute{
			MarkdownDescription: "Base64 encoded TSIG secret used to sign the dynamic DNS updates. Write-only: it is sent to OPNsense on create and when `ddns_domain_key_secret_wo_version` changes, and never stored in state. Otherwise the secret on OPNsense is kept.",
			Optional:            true,
			Sensitive:           true,
			WriteOnly:           true,
			Validators: []validator.String{
				stringvalidator.RegexMatches(regexp.MustCompile(`^[A-Za-z0-9+/]+={0,2}$`), "must be base64 encoded"),
				stringvalidator.AlsoRequires(path.MatchRoot("ddns_domain_key_secret_wo_version")),
			},
		},
		"ddns_domain_key_secret_wo_version": schema.Int64Attribute{
			MarkdownDescription: "Version of `ddns_domain_key_secret_wo`. Change it to send the secret to OPNsense again.",
			Optional:            true,
		},
		"ddns_domain_key_algorithm": schema.StringAttribute{
			MarkdownDescription: "TSIG algorithm of the key, required when a TSIG secret is set. One of `\"hmac-md5\"`, `\"hmac-sha1\"`, `\"hmac-sha224\"`, `\"hmac-sha256\"`, `\"hmac-sha384\"`, `\"hmac-sha512\"`. When unset, Terraform keeps the value configured in OPNsense; a new subnet gets `\"\"`.",
			Optional:            true,
			Computed:            true,
			Validators: []validator.String{
				stringvalidator.OneOf(append([]string{""}, ddnsKeyAlgorithms...)...),
			},
			PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		},
		"ddns_override_no_update":     optionalBool("When enabled, Kea updates DNS even if the client asked the server not to (FQDN option N flag)."),
		"ddns_override_client_update": optionalBool("When enabled, Kea performs the forward DNS update itself even if the client asked to do it (FQDN option S flag)."),
		"ddns_update_on_renew":        optionalBool("When enabled, Kea sends DNS updates on every lease renewal instead of only when the lease is new or its name changed."),
		"ddns_conflict_resolution_mode": schema.StringAttribute{
			MarkdownDescription: "How Kea resolves conflicts with existing DNS entries. One of `\"no-check-with-dhcid\"`, `\"check-exists-with-dhcid\"`, `\"no-check-without-dhcid\"`, or `\"\"` for the Kea default (`check-with-dhcid`). When unset, Terraform keeps the value configured in OPNsense; a new subnet gets `\"\"`.",
			Optional:            true,
			Computed:            true,
			Validators: []validator.String{
				stringvalidator.OneOf(append([]string{""}, ddnsConflictResolutionModes...)...),
			},
			PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		},
	}
}

func subnetDdnsDataSourceAttributes() map[string]dschema.Attribute {
	s := func(d string) dschema.StringAttribute {
		return dschema.StringAttribute{MarkdownDescription: d, Computed: true}
	}
	b := func(d string) dschema.BoolAttribute {
		return dschema.BoolAttribute{MarkdownDescription: d, Computed: true}
	}
	return map[string]dschema.Attribute{
		"ddns_forward_zone":             s("Forward DNS zone that Kea sends dynamic DNS updates to for this subnet."),
		"ddns_reverse_zone":             s("Reverse DNS zone that Kea sends PTR updates to for this subnet."),
		"ddns_qualifying_suffix":        s("Suffix appended to partial client hostnames in DNS updates."),
		"ddns_dns_server":               s("IP address of the DNS server that receives the dynamic DNS updates."),
		"ddns_dns_port":                 dschema.Int64Attribute{MarkdownDescription: "Port of the DNS server that receives the dynamic DNS updates (`-1` means the default port).", Computed: true},
		"ddns_domain_key_name":          s("Name of the TSIG key used to sign the dynamic DNS updates. The TSIG secret is not exposed."),
		"ddns_domain_key_algorithm":     s("TSIG algorithm of the key."),
		"ddns_override_no_update":       b("Whether Kea updates DNS even if the client asked it not to."),
		"ddns_override_client_update":   b("Whether Kea performs the forward DNS update even if the client asked to do it."),
		"ddns_update_on_renew":          b("Whether Kea sends DNS updates on every lease renewal."),
		"ddns_conflict_resolution_mode": s("How Kea resolves conflicts with existing DNS entries (`\"\"` is the Kea default)."),
	}
}
