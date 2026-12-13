package radvd

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/radvd"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// defaultHopLimit is AdvCurHopLimit's model default. OPNsense before 26.7 has
// no such field and returns it empty; radvd then also uses 64.
const defaultHopLimit = 64

const maxLifetime = int64(4294967295)

// entryResourceModel describes the resource data model.
type entryResourceModel struct {
	Enabled             types.Bool   `tfsdk:"enabled"`
	Interface           types.String `tfsdk:"interface"`
	Constructor         types.String `tfsdk:"constructor"`
	Mode                types.String `tfsdk:"mode"`
	MinInterval         types.Int64  `tfsdk:"min_interval"`
	MaxInterval         types.Int64  `tfsdk:"max_interval"`
	Priority            types.String `tfsdk:"priority"`
	DeprecatePrefix     types.String `tfsdk:"deprecate_prefix"`
	RemoveAdvOnExit     types.String `tfsdk:"remove_adv_on_exit"`
	DefaultLifetime     types.Int64  `tfsdk:"default_lifetime"`
	PreferredLifetime   types.Int64  `tfsdk:"preferred_lifetime"`
	ValidLifetime       types.Int64  `tfsdk:"valid_lifetime"`
	SourceAddress       types.String `tfsdk:"source_address"`
	Nat64Prefix         types.String `tfsdk:"nat64_prefix"`
	Nat64PrefixLifetime types.Int64  `tfsdk:"nat64_prefix_lifetime"`
	LinkMTU             types.Int64  `tfsdk:"link_mtu"`
	HopLimit            types.Int64  `tfsdk:"hop_limit"`
	DNS                 types.Bool   `tfsdk:"dns"`
	RDNSS               types.Set    `tfsdk:"rdnss"`
	RDNSSLifetime       types.Int64  `tfsdk:"rdnss_lifetime"`
	DNSSL               types.Set    `tfsdk:"dnssl"`
	DNSSLLifetime       types.Int64  `tfsdk:"dnssl_lifetime"`
	Routes              types.Set    `tfsdk:"routes"`
	RouteLifetime       types.Int64  `tfsdk:"route_lifetime"`
	RemoveRoute         types.String `tfsdk:"remove_route"`

	Id types.String `tfsdk:"id"`
}

func emptyStringAttr(description string, validators ...validator.String) schema.StringAttribute {
	return schema.StringAttribute{
		MarkdownDescription: description + " Defaults to `\"\"`.",
		Optional:            true,
		Computed:            true,
		Default:             stringdefault.StaticString(""),
		Validators:          validators,
	}
}

// onOffAttr is an "Automatic" (empty) / on / off dropdown.
func onOffAttr(description string) schema.StringAttribute {
	return emptyStringAttr(description+" `\"\"` is automatic: `on`, or `off` when the source address is a CARP address. Otherwise `on` or `off`.",
		stringvalidator.OneOf("", "on", "off"))
}

func unsetInt64Attr(description string, min int64, max int64) schema.Int64Attribute {
	return schema.Int64Attribute{
		MarkdownDescription: description + " Set to `-1` to leave unset. Defaults to `-1`.",
		Optional:            true,
		Computed:            true,
		Default:             int64default.StaticInt64(-1),
		Validators: []validator.Int64{int64validator.Any(
			int64validator.OneOf(-1),
			int64validator.Between(min, max),
		)},
	}
}

func int64Attr(description string, def int64, min int64, max int64) schema.Int64Attribute {
	return schema.Int64Attribute{
		MarkdownDescription: description + " Defaults to `" + tools.Int64ToString(def) + "`.",
		Optional:            true,
		Computed:            true,
		Default:             int64default.StaticInt64(def),
		Validators:          []validator.Int64{int64validator.Between(min, max)},
	}
}

func boolAttr(description string, def bool) schema.BoolAttribute {
	defText := "false"
	if def {
		defText = "true"
	}
	return schema.BoolAttribute{
		MarkdownDescription: description + " Defaults to `" + defText + "`.",
		Optional:            true,
		Computed:            true,
		Default:             booldefault.StaticBool(def),
	}
}

func setAttr(description string, validators ...validator.Set) schema.SetAttribute {
	return schema.SetAttribute{
		MarkdownDescription: description + " Defaults to `[]`.",
		Optional:            true,
		Computed:            true,
		ElementType:         types.StringType,
		Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
		Validators:          validators,
	}
}

func entryResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Configure the router advertisements (radvd) of one interface (Services > Router Advertisements). " +
			"An interface without an entry uses OPNsense's automatic settings when it tracks a prefix (track6): " +
			"the same flags as `mode = \"assist\"`. Import with the interface identifier (e.g. `opt1`) or the entry UUID.",
		Version: 1,
		Attributes: map[string]schema.Attribute{
			"enabled": boolAttr("Whether to enable this entry. A disabled entry also stops the automatic router advertisements on a track6 interface.", true),
			"interface": schema.StringAttribute{
				MarkdownDescription: "Identifier of the interface that sends the router advertisements (e.g. `lan`, `opt1`). One entry per interface.",
				Required:            true,
				Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"constructor": emptyStringAttr("Identifier of the interface to construct the prefix from (its IPv6 addresses). " +
				"In most cases an NDP proxy is required if the same prefix is shared by multiple interfaces. Must differ from `interface`."),
			"mode": schema.StringAttribute{
				MarkdownDescription: "Flags in the router advertisements: `router` (Router Only: no SLAAC and no DHCPv6), `unmanaged` (SLAAC, A flag), " +
					"`managed` (stateful DHCPv6, M+O flags), `assist` (Assisted: stateful DHCPv6 and SLAAC, M+O+A flags) or " +
					"`stateless` (stateless DHCPv6 and SLAAC, O+A flags). Defaults to `\"stateless\"`.",
				Optional:   true,
				Computed:   true,
				Default:    stringdefault.StaticString("stateless"),
				Validators: []validator.String{stringvalidator.OneOf("router", "unmanaged", "managed", "assist", "stateless")},
			},
			"min_interval": int64Attr("The minimum time allowed between sending unsolicited multicast router advertisements from the interface, in seconds. "+
				"At most 75% of `max_interval`.", 200, 3, maxLifetime),
			"max_interval": int64Attr("The maximum time allowed between sending unsolicited multicast router advertisements from the interface, in seconds.", 600, 4, 1800),
			"priority": schema.StringAttribute{
				MarkdownDescription: "Router preference (priority) in the router advertisements: `low`, `medium` or `high`. Defaults to `\"medium\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("medium"),
				Validators:          []validator.String{stringvalidator.OneOf("low", "medium", "high")},
			},
			"deprecate_prefix":   onOffAttr("Deprecate advertised prefixes on shutdown by announcing a zero preferred lifetime."),
			"remove_adv_on_exit": onOffAttr("Upon shutdown, send a final advertisement with zero router lifetime."),
			"default_lifetime": unsetInt64Attr("Lifetime in seconds this router is considered a valid default router. "+
				"Must be between `max_interval` and 9000.", 4, 9000),
			"preferred_lifetime": unsetInt64Attr("Lifetime in seconds addresses remain preferred for new connections.", 1, maxLifetime),
			"valid_lifetime":     unsetInt64Attr("Lifetime in seconds addresses remain valid before becoming unusable.", 1, maxLifetime),
			"source_address": emptyStringAttr("IPv6 link-local virtual IP on `interface` to use as source address of the router advertisements, " +
				"without zone index or netmask. If a CARP address is used, `deprecate_prefix` and `remove_route` are both `off` by default."),
			"nat64_prefix": emptyStringAttr("The NAT64 prefix included in the router advertisements, in CIDR notation with a prefix size of 32, 40, 48, 56, 64 or 96. " +
				"The \"well-known prefix\" reserved for this service is `64:ff9b::/96`."),
			"nat64_prefix_lifetime": unsetInt64Attr("Lifetime in seconds the NAT64 prefix will remain valid before becoming unusable. Requires OPNsense 26.7 or later.", 1, maxLifetime),
			"link_mtu":              unsetInt64Attr("Advertise a specific MTU to clients. Must be valid for the link.", 1280, 65535),
			"hop_limit": int64Attr("Controls the maximum number of hops a packet can traverse before being discarded. `0` means unspecified (by this router). "+
				"Requires OPNsense 26.7 or later (earlier versions always use 64).", defaultHopLimit, 0, 255),
			"dns": boolAttr("Whether to send the embedded DNS configuration (RFC 8106): `rdnss` and `dnssl`.", true),
			"rdnss": setAttr("Up to three recursive DNS servers (RDNSS) to advertise. When empty, OPNsense uses this interface's IP address when a DNS service "+
				"listens on port 53, or the configured global DNS servers.", setvalidator.SizeAtMost(3)),
			"rdnss_lifetime": unsetInt64Attr("Lifetime in seconds for advertised recursive DNS servers.", 1, maxLifetime),
			"dnssl":          setAttr("DNS search list (DNSSL) to advertise. When empty, OPNsense uses the domain name of this system."),
			"dnssl_lifetime": unsetInt64Attr("Lifetime in seconds for advertised DNS search domains.", 1, maxLifetime),
			"routes":         setAttr("More specific routes to advertise, in CIDR format (e.g. `2001:db8:1::/64`)."),
			"route_lifetime": unsetInt64Attr("Lifetime in seconds for advertised routes.", 1, maxLifetime),
			"remove_route":   onOffAttr("Withdraw advertised routes on shutdown by sending a zero lifetime."),
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the entry.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func entryDataSourceSchema() dschema.Schema {
	str := func(d string) dschema.StringAttribute {
		return dschema.StringAttribute{MarkdownDescription: d, Computed: true}
	}
	num := func(d string) dschema.Int64Attribute {
		return dschema.Int64Attribute{MarkdownDescription: d + " (`-1` when unset).", Computed: true}
	}
	boolean := func(d string) dschema.BoolAttribute {
		return dschema.BoolAttribute{MarkdownDescription: d, Computed: true}
	}
	set := func(d string) dschema.SetAttribute {
		return dschema.SetAttribute{MarkdownDescription: d, Computed: true, ElementType: types.StringType}
	}
	return dschema.Schema{
		MarkdownDescription: "Read the router advertisement (radvd) entry of an interface (Services > Router Advertisements).",
		Attributes: map[string]dschema.Attribute{
			"interface": dschema.StringAttribute{
				MarkdownDescription: "Identifier of the interface (e.g. `lan`, `opt1`) to read the entry of.",
				Required:            true,
			},
			"enabled":               boolean("Whether this entry is enabled."),
			"constructor":           str("Identifier of the interface the prefix is constructed from."),
			"mode":                  str("Flags in the router advertisements (`router`, `unmanaged`, `managed`, `assist` or `stateless`)."),
			"min_interval":          num("Minimum time between unsolicited router advertisements, in seconds"),
			"max_interval":          num("Maximum time between unsolicited router advertisements, in seconds"),
			"priority":              str("Router preference (`low`, `medium` or `high`)."),
			"deprecate_prefix":      str("Whether prefixes are deprecated on shutdown (`on`, `off`, or empty for automatic)."),
			"remove_adv_on_exit":    str("Whether a final advertisement is sent on shutdown (`on`, `off`, or empty for automatic)."),
			"default_lifetime":      num("Lifetime in seconds this router is a valid default router"),
			"preferred_lifetime":    num("Lifetime in seconds addresses remain preferred"),
			"valid_lifetime":        num("Lifetime in seconds addresses remain valid"),
			"source_address":        str("Link-local virtual IP used as source address."),
			"nat64_prefix":          str("NAT64 prefix included in the router advertisements."),
			"nat64_prefix_lifetime": num("Lifetime in seconds of the NAT64 prefix"),
			"link_mtu":              num("MTU advertised to clients"),
			"hop_limit":             num("Advertised hop limit"),
			"dns":                   boolean("Whether the embedded DNS configuration (RFC 8106) is sent."),
			"rdnss":                 set("Recursive DNS servers advertised."),
			"rdnss_lifetime":        num("Lifetime in seconds for advertised recursive DNS servers"),
			"dnssl":                 set("DNS search list advertised."),
			"dnssl_lifetime":        num("Lifetime in seconds for advertised DNS search domains"),
			"routes":                set("More specific routes advertised."),
			"route_lifetime":        num("Lifetime in seconds for advertised routes"),
			"remove_route":          str("Whether routes are withdrawn on shutdown (`on`, `off`, or empty for automatic)."),
			"id":                    dschema.StringAttribute{MarkdownDescription: "UUID of the entry.", Computed: true},
		},
	}
}

func convertEntrySchemaToStruct(d *entryResourceModel) (*radvd.Entry, error) {
	return &radvd.Entry{
		Enabled:             tools.BoolToString(d.Enabled.ValueBool()),
		Interface:           api.SelectedMap(d.Interface.ValueString()),
		Constructor:         api.SelectedMap(d.Constructor.ValueString()),
		Mode:                api.SelectedMap(d.Mode.ValueString()),
		DeprecatePrefix:     api.SelectedMap(d.DeprecatePrefix.ValueString()),
		RemoveAdvOnExit:     api.SelectedMap(d.RemoveAdvOnExit.ValueString()),
		RemoveRoute:         api.SelectedMap(d.RemoveRoute.ValueString()),
		Routes:              api.SelectedMapList(tools.SetToStringSlice(d.Routes)),
		RDNSS:               api.SelectedMapList(tools.SetToStringSlice(d.RDNSS)),
		DNSSL:               api.SelectedMapList(tools.SetToStringSlice(d.DNSSL)),
		DNS:                 tools.BoolToString(d.DNS.ValueBool()),
		MinInterval:         tools.Int64ToString(d.MinInterval.ValueInt64()),
		MaxInterval:         tools.Int64ToString(d.MaxInterval.ValueInt64()),
		DNSSLLifetime:       tools.Int64ToStringNegative(d.DNSSLLifetime.ValueInt64()),
		DefaultLifetime:     tools.Int64ToStringNegative(d.DefaultLifetime.ValueInt64()),
		LinkMTU:             tools.Int64ToStringNegative(d.LinkMTU.ValueInt64()),
		PreferredLifetime:   tools.Int64ToStringNegative(d.PreferredLifetime.ValueInt64()),
		SourceAddress:       d.SourceAddress.ValueString(),
		RDNSSLifetime:       tools.Int64ToStringNegative(d.RDNSSLifetime.ValueInt64()),
		RouteLifetime:       tools.Int64ToStringNegative(d.RouteLifetime.ValueInt64()),
		ValidLifetime:       tools.Int64ToStringNegative(d.ValidLifetime.ValueInt64()),
		Priority:            api.SelectedMap(d.Priority.ValueString()),
		Nat64Prefix:         d.Nat64Prefix.ValueString(),
		Nat64PrefixLifetime: tools.Int64ToStringNegative(d.Nat64PrefixLifetime.ValueInt64()),
		HopLimit:            tools.Int64ToString(d.HopLimit.ValueInt64()),
	}, nil
}

func convertEntryStructToSchema(d *radvd.Entry) (*entryResourceModel, error) {
	hopLimit := int64(defaultHopLimit)
	if d.HopLimit != "" {
		hopLimit = tools.StringToInt64(d.HopLimit)
	}
	return &entryResourceModel{
		Enabled:             types.BoolValue(tools.StringToBool(d.Enabled)),
		Interface:           types.StringValue(d.Interface.String()),
		Constructor:         types.StringValue(d.Constructor.String()),
		Mode:                types.StringValue(d.Mode.String()),
		MinInterval:         types.Int64Value(tools.StringToInt64(d.MinInterval)),
		MaxInterval:         types.Int64Value(tools.StringToInt64(d.MaxInterval)),
		Priority:            types.StringValue(d.Priority.String()),
		DeprecatePrefix:     types.StringValue(d.DeprecatePrefix.String()),
		RemoveAdvOnExit:     types.StringValue(d.RemoveAdvOnExit.String()),
		DefaultLifetime:     types.Int64Value(tools.StringToInt64(d.DefaultLifetime)),
		PreferredLifetime:   types.Int64Value(tools.StringToInt64(d.PreferredLifetime)),
		ValidLifetime:       types.Int64Value(tools.StringToInt64(d.ValidLifetime)),
		SourceAddress:       types.StringValue(d.SourceAddress),
		Nat64Prefix:         types.StringValue(d.Nat64Prefix),
		Nat64PrefixLifetime: types.Int64Value(tools.StringToInt64(d.Nat64PrefixLifetime)),
		LinkMTU:             types.Int64Value(tools.StringToInt64(d.LinkMTU)),
		HopLimit:            types.Int64Value(hopLimit),
		DNS:                 types.BoolValue(tools.StringToBool(d.DNS)),
		RDNSS:               tools.StringSliceToSet(d.RDNSS),
		RDNSSLifetime:       types.Int64Value(tools.StringToInt64(d.RDNSSLifetime)),
		DNSSL:               tools.StringSliceToSet(d.DNSSL),
		DNSSLLifetime:       types.Int64Value(tools.StringToInt64(d.DNSSLLifetime)),
		Routes:              tools.StringSliceToSet(d.Routes),
		RouteLifetime:       types.Int64Value(tools.StringToInt64(d.RouteLifetime)),
		RemoveRoute:         types.StringValue(d.RemoveRoute.String()),
	}, nil
}
