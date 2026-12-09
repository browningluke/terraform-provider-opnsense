package dnsmasq

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/dnsmasq"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/defaults"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "dnsmasq_settings"

type settingsResourceModel struct {
	Enabled                types.Bool                    `tfsdk:"enabled"`
	Interfaces             types.Set                     `tfsdk:"interfaces"`
	StrictInterfaceBinding types.Bool                    `tfsdk:"strict_interface_binding"`
	DNS                    *settingsDNSModel             `tfsdk:"dns"`
	QueryForwarding        *settingsQueryForwardingModel `tfsdk:"dns_query_forwarding"`
	DHCP                   *settingsDHCPModel            `tfsdk:"dhcp"`
	Legacy                 *settingsLegacyModel          `tfsdk:"legacy"`
	Id                     types.String                  `tfsdk:"id"`
}

type settingsDNSModel struct {
	Port          types.Int64 `tfsdk:"port"`
	DNSSEC        types.Bool  `tfsdk:"dnssec"`
	NoHosts       types.Bool  `tfsdk:"no_hosts"`
	ExpandHosts   types.Bool  `tfsdk:"expand_hosts"`
	LogQueries    types.Bool  `tfsdk:"log_queries"`
	DNSForwardMax types.Int64 `tfsdk:"dns_forward_max"`
	CacheSize     types.Int64 `tfsdk:"cache_size"`
	LocalTTL      types.Int64 `tfsdk:"local_ttl"`
	NoIdent       types.Bool  `tfsdk:"no_ident"`
}

type settingsQueryForwardingModel struct {
	StrictOrder      types.Bool   `tfsdk:"strict_order"`
	DomainNeeded     types.Bool   `tfsdk:"domain_needed"`
	NoResolv         types.Bool   `tfsdk:"no_resolv"`
	NoPrivateReverse types.Bool   `tfsdk:"no_private_reverse"`
	AddMac           types.String `tfsdk:"add_mac"`
	AddSubnet        types.Bool   `tfsdk:"add_subnet"`
	StripSubnet      types.Bool   `tfsdk:"strip_subnet"`
}

type settingsDHCPModel struct {
	NoInterfaces   types.Set    `tfsdk:"no_interfaces"`
	FQDN           types.Bool   `tfsdk:"fqdn"`
	Domain         types.String `tfsdk:"domain"`
	Local          types.Bool   `tfsdk:"local"`
	LeaseMax       types.Int64  `tfsdk:"lease_max"`
	Authoritative  types.Bool   `tfsdk:"authoritative"`
	ReplyDelay     types.Int64  `tfsdk:"reply_delay"`
	DefaultFWRules types.Bool   `tfsdk:"default_fw_rules"`
	EnableRA       types.Bool   `tfsdk:"enable_ra"`
	HostPing       types.Bool   `tfsdk:"host_ping"`
	DisableHASync  types.Bool   `tfsdk:"disable_ha_sync"`
	LogDHCP        types.Bool   `tfsdk:"log_dhcp"`
	LogQuiet       types.Bool   `tfsdk:"log_quiet"`
}

type settingsLegacyModel struct {
	RegisterDHCPLeases types.Bool   `tfsdk:"register_dhcp_leases"`
	DHCPDomainOverride types.String `tfsdk:"dhcp_domain_override"`
	RegisterDHCPStatic types.Bool   `tfsdk:"register_dhcp_static_mappings"`
	PreferDHCP         types.Bool   `tfsdk:"prefer_dhcp"`
}

func settingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Global dnsmasq DNS and DHCP settings (Services: Dnsmasq DNS & DHCP: General). " +
			"This is a singleton: import it with ID `" + settingsID + "` before managing it. " +
			"Destroying it only removes it from state; the firewall keeps its settings.",
		Attributes: map[string]schema.Attribute{
			"enabled":                  optionalBool("Enable Dnsmasq. Defaults to `false`.", false),
			"interfaces":               optionalStringSet("Interface IPs used to respond to queries from clients. If no interfaces are selected, Dnsmasq will listen on all available IPv4 and IPv6 addresses by default. However, DHCP related firewall rules will only be added for explicitly selected interfaces, never for all interfaces. Example `[\"lan\", \"opt1\"]`."),
			"strict_interface_binding": optionalBool("By default we bind the wildcard address, even when listening on some interfaces. Requests that should not be handled are discarded, this has the advantage of working even when interfaces come and go and change address. This option forces binding to only the interfaces we are listening on, which is less stable in non static environments. Defaults to `false`.", false),
			"dns": settingsGroup("DNS settings (the DNS section of the General page).", map[string]schema.Attribute{
				"port":            optionalInt("The port used for responding to DNS queries. It should normally be left blank unless another service needs to bind to TCP/UDP port 53. Setting this to zero (`0`) completely disables DNS function, e.g. for DHCP only alongside Unbound.", int64validator.Between(0, 65535)),
				"dnssec":          optionalBool("Validate DNSSEC. Defaults to `false`.", false),
				"no_hosts":        optionalBool("Do not read hostnames in `/etc/hosts`. Defaults to `false`.", false),
				"expand_hosts":    optionalBool("Append the configured domain to simple hostnames read from hosts files. Defaults to `false`.", false),
				"log_queries":     optionalBool("Log the results of DNS queries. Defaults to `false`.", false),
				"dns_forward_max": optionalInt("Set the maximum number of concurrent DNS queries. On configurations with tight resources, this value may need to be reduced.", int64validator.AtLeast(0)),
				"cache_size":      optionalInt("Set the size of the cache. Setting the cache size to zero disables caching. Please note that huge cache size impacts performance.", int64validator.AtLeast(0)),
				"local_ttl":       optionalInt("This option allows a time-to-live (in seconds) to be given for local DNS entries, i.e. `/etc/hosts` or DHCP leases. This will reduce the load on the server at the expense of clients using stale data under some circumstances. A value of zero will disable client-side caching.", int64validator.AtLeast(0)),
				"no_ident":        optionalBool("Do not respond to class CHAOS and type TXT in domain bind queries. Without this option being set, the cache statistics are also available in the DNS as answers to queries of class CHAOS and type TXT in domain bind. Defaults to `true`.", true),
			}),
			"dns_query_forwarding": settingsGroup("DNS query forwarding settings.", map[string]schema.Attribute{
				"strict_order":       optionalBool("If this option is set, we will query the DNS servers sequentially in the order specified (System: General Setup: DNS Servers), rather than all at once in parallel. Defaults to `false`.", false),
				"domain_needed":      optionalBool("If this option is set, we will not forward A or AAAA queries for plain names, without dots or domain parts, to upstream name servers. If the name is not known from `/etc/hosts` or DHCP then a \"not found\" answer is returned. Defaults to `false`.", false),
				"no_resolv":          optionalBool("If this option is set, DNS forwarding to system nameservers (defined in System: General Setup: DNS Servers) will be disabled. Upstream servers defined in Services: Dnsmasq DNS & DHCP: Domains will still be used. This option is recommended when Unbound forwards local domain queries to Dnsmasq, so that all queries terminate without further lookups if they are unknown. Defaults to `false`.", false),
				"no_private_reverse": optionalBool("If this option is set, we will not forward reverse DNS lookups (PTR) for private addresses (RFC 1918) to upstream name servers. Any entries in the Domain Overrides section forwarding private `n.n.n.in-addr.arpa` names to a specific server are still forwarded. If the IP to name is not known from `/etc/hosts`, DHCP or a specific domain override then a \"not found\" answer is immediately returned. Defaults to `false`.", false),
				"add_mac": schema.StringAttribute{
					MarkdownDescription: "Add the MAC address of the requestor to DNS queries which are forwarded upstream. The MAC address will only be added if the upstream DNS Server is in the same subnet as the requestor. Since this is not standardized, it should be considered experimental. This is useful for selective DNS filtering on the upstream DNS server. One of `standard`, `base64`, `text`, or empty to disable. Defaults to `\"\"`.",
					Optional:            true,
					Computed:            true,
					Default:             stringdefault.StaticString(""),
					Validators:          []validator.String{stringvalidator.OneOf("", "standard", "base64", "text")},
				},
				"add_subnet":   optionalBool("Add the real client IPv4 and IPv6 addresses (`add-subnet=32,128`) to DNS queries which are forwarded upstream. Be careful setting this option as it can undermine privacy. This is useful for selective DNS filtering on the upstream DNS server. Defaults to `false`.", false),
				"strip_subnet": optionalBool("Strip the subnet received by a downstream DNS server. If \"Add subnet\" (`add_subnet`) is used and the downstream DNS server already added a subnet, Dnsmasq will not replace it without setting \"Strip subnet\". Defaults to `false`.", false),
			}),
			"dhcp": settingsGroup("DHCP settings.", map[string]schema.Attribute{
				"no_interfaces":    optionalStringSet("Do not provide DHCP, TFTP or router advertisement on the specified interfaces, but do provide DNS service. Please note that Dnsmasq continues to listen on the default DHCP ports as long as any DHCP ranges are configured; setting this option only ignores these packets on the selected interfaces."),
				"fqdn":             optionalBool("If disabled, registers the unqualified names of DHCP clients into the DNS (e.g. `smartphone`), in which case they should be unique. If enabled, the qualified name (e.g. `smartphone.lan.internal`) is registered. This option must be enabled if you are forwarding from Unbound to Dnsmasq for specific local domains. Defaults to `true`.", true),
				"domain":           optionalString("To ensure that all names have a domain part, there must be a default domain specified when DHCP FQDN is set. Leave empty to use the system domain."),
				"local":            optionalBool("Sets all DHCP domains as local. This will configure this DNS server as authoritative; it will not forward queries to any upstream servers for these domains. Defaults to `true`.", true),
				"lease_max":        optionalInt("Limits Dnsmasq to the specified maximum number of DHCP leases. This limit is to prevent DoS attacks from hosts which create thousands of leases and use lots of memory in the Dnsmasq process.", int64validator.AtLeast(0)),
				"authoritative":    optionalBool("Should be set when Dnsmasq is definitely the only DHCP server on a network. For DHCPv4, it changes the behaviour from strict RFC compliance so that DHCP requests on unknown leases from unknown hosts are not ignored. Defaults to `false`.", false),
				"reply_delay":      optionalInt("Delays sending DHCPOFFER and PROXYDHCP replies for at least the specified number of seconds. This can be practical for split DHCP solutions, to make sure the secondary server answers slower than the primary. Must be between `0` and `60`.", int64validator.Between(0, 60)),
				"default_fw_rules": optionalBool("Automatically register firewall rules to allow DHCP traffic for all explicitly selected interfaces, can be disabled for more fine grained control if needed. Defaults to `true`.", true),
				"enable_ra":        optionalBool("Setting this will enable Router Advertisements for all configured DHCPv6 ranges with the managed address bits set, and the use SLAAC bit reset. To change this default, select a combination of the possible options in the individual DHCPv6 ranges. Keep in mind that this is a global option; if there are configured DHCPv6 ranges, RAs will be sent unconditionally and cannot be deactivated selectively. Setting Router Advertisement modes in DHCPv6 ranges will have no effect without this global option enabled. Defaults to `false`.", false),
				"host_ping":        optionalBool("By default, the DHCP server will use a ping to ensure that an address is not in use before allocating it to a host. Defaults to `true`.", true),
				"disable_ha_sync":  optionalBool("Ignore the DHCP general settings from being updated using HA sync. Defaults to `false`.", false),
				"log_dhcp":         optionalBool("Extra logging for DHCP, log all the options sent to DHCP clients and the tags used to determine them. Defaults to `false`.", false),
				"log_quiet":        optionalBool("Suppress logging of the routine operation of DHCP, RA and TFTP. Errors and problems will still be logged. Defaults to `false`.", false),
			}),
			"legacy": settingsGroup("Settings for registering ISC / KEA DHCP (legacy) leases and static mappings in DNS.", map[string]schema.Attribute{
				"register_dhcp_leases":          optionalBool("If this option is set, then machines that specify their hostname when requesting a DHCP lease will be registered, so that their name can be resolved. Applies to ISC DHCPv4 leases (legacy). Defaults to `false`.", false),
				"dhcp_domain_override":          optionalString("The domain name to use for DHCP hostname registration. If empty, the default system domain is used. Note that all DHCP leases will be assigned to the same domain. If this is undesired, static DHCP lease registration is able to provide coherent mappings. Applies to ISC DHCP (legacy)."),
				"register_dhcp_static_mappings": optionalBool("If this option is set, then DHCP static mappings will be registered, so that their name can be resolved. Applies to ISC DHCP (legacy). Defaults to `false`.", false),
				"prefer_dhcp":                   optionalBool("If this option is set, then DHCP mappings will be resolved before the manual list of names below. This only affects the name given for a reverse lookup (PTR). Applies to ISC DHCP (legacy). Defaults to `false`.", false),
			}),

			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + settingsID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

// settingsGroup is an optional nested group. When it is omitted its attributes
// take their defaults, as they would if they were written out.
func settingsGroup(desc string, attrs map[string]schema.Attribute) schema.SingleNestedAttribute {
	types_, values := map[string]attr.Type{}, map[string]attr.Value{}
	ctx := context.Background()
	for name, a := range attrs {
		types_[name] = a.GetType()
		switch v := a.(type) {
		case schema.BoolAttribute:
			r := &defaults.BoolResponse{}
			v.Default.DefaultBool(ctx, defaults.BoolRequest{}, r)
			values[name] = r.PlanValue
		case schema.StringAttribute:
			r := &defaults.StringResponse{}
			v.Default.DefaultString(ctx, defaults.StringRequest{}, r)
			values[name] = r.PlanValue
		case schema.SetAttribute:
			r := &defaults.SetResponse{}
			v.Default.DefaultSet(ctx, defaults.SetRequest{}, r)
			values[name] = r.PlanValue
		case schema.Int64Attribute:
			values[name] = types.Int64Null()
		default:
			panic(fmt.Sprintf("settingsGroup: unsupported attribute %q (%T)", name, a))
		}
	}
	return schema.SingleNestedAttribute{
		MarkdownDescription: desc,
		Optional:            true,
		Computed:            true,
		Default:             objectdefault.StaticValue(types.ObjectValueMust(types_, values)),
		Attributes:          attrs,
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) *dnsmasq.GeneralSettings {
	b := tools.BoolToString
	n, f, h, l := d.DNS, d.QueryForwarding, d.DHCP, d.Legacy
	return &dnsmasq.GeneralSettings{
		IsEnabled:                               b(d.Enabled.ValueBool()),
		Interface:                               tools.SetToStringSlice(d.Interfaces),
		StrictInterfaceBinding:                  b(d.StrictInterfaceBinding.ValueBool()),
		DNS_Port:                                intToAPI(n.Port),
		DNS_ExpandHosts:                         b(n.ExpandHosts.ValueBool()),
		DNS_DNSSEC:                              b(n.DNSSEC.ValueBool()),
		DNS_NoHostLookup:                        b(n.NoHosts.ValueBool()),
		DNS_LogDnsQueries:                       b(n.LogQueries.ValueBool()),
		DNS_MaxConcurrentQueries:                intToAPI(n.DNSForwardMax),
		DNS_CacheSize:                           intToAPI(n.CacheSize),
		DNS_LocalEntryTTL:                       intToAPI(n.LocalTTL),
		DNS_NoIdent:                             b(n.NoIdent.ValueBool()),
		DNS_QF_QuerySequentially:                b(f.StrictOrder.ValueBool()),
		DNS_QF_RequireDomain:                    b(f.DomainNeeded.ValueBool()),
		DNS_QF_DoNotForwardSystemDNS:            b(f.NoResolv.ValueBool()),
		DNS_QF_DoNotForwardPrivateReverseLookup: b(f.NoPrivateReverse.ValueBool()),
		DNS_QF_AddMac:                           api.SelectedMap(f.AddMac.ValueString()),
		DNS_QF_AddSubnet:                        b(f.AddSubnet.ValueBool()),
		DNS_QF_StripSubnet:                      b(f.StripSubnet.ValueBool()),
		Legacy_RegisterISCDhcp4Leases:           b(l.RegisterDHCPLeases.ValueBool()),
		Legacy_DhcpDomainOverride:               l.DHCPDomainOverride.ValueString(),
		Legacy_RegisterDhcpStaticMappings:       b(l.RegisterDHCPStatic.ValueBool()),
		Legacy_PreferDhcp:                       b(l.PreferDHCP.ValueBool()),
		DHCPSettings: dnsmasq.GeneralDHCPSettings{
			InterfaceNoDhcp:       tools.SetToStringSlice(h.NoInterfaces),
			FQDN:                  b(h.FQDN.ValueBool()),
			DefaultDomain:         h.Domain.ValueString(),
			LocalDomain:           b(h.Local.ValueBool()),
			MaxLeases:             intToAPI(h.LeaseMax),
			Authoritative:         b(h.Authoritative.ValueBool()),
			ReplyDelay:            intToAPI(h.ReplyDelay),
			RegisterFirewallRules: b(h.DefaultFWRules.ValueBool()),
			RouterAdvertisements:  b(h.EnableRA.ValueBool()),
			HostPing:              b(h.HostPing.ValueBool()),
			DisableHASync:         b(h.DisableHASync.ValueBool()),
			LogDhcp:               b(h.LogDHCP.ValueBool()),
			LogQuiet:              b(h.LogQuiet.ValueBool()),
		},
	}
}

func convertSettingsStructToSchema(s *dnsmasq.GeneralSettings) *settingsResourceModel {
	b := tools.StringToBool
	h := s.DHCPSettings
	return &settingsResourceModel{
		Enabled:                types.BoolValue(b(s.IsEnabled)),
		Interfaces:             tools.StringSliceToSet(s.Interface),
		StrictInterfaceBinding: types.BoolValue(b(s.StrictInterfaceBinding)),
		DNS: &settingsDNSModel{
			Port:          tools.StringToInt64Null(s.DNS_Port),
			DNSSEC:        types.BoolValue(b(s.DNS_DNSSEC)),
			NoHosts:       types.BoolValue(b(s.DNS_NoHostLookup)),
			ExpandHosts:   types.BoolValue(b(s.DNS_ExpandHosts)),
			LogQueries:    types.BoolValue(b(s.DNS_LogDnsQueries)),
			DNSForwardMax: tools.StringToInt64Null(s.DNS_MaxConcurrentQueries),
			CacheSize:     tools.StringToInt64Null(s.DNS_CacheSize),
			LocalTTL:      tools.StringToInt64Null(s.DNS_LocalEntryTTL),
			NoIdent:       types.BoolValue(b(s.DNS_NoIdent)),
		},
		QueryForwarding: &settingsQueryForwardingModel{
			StrictOrder:      types.BoolValue(b(s.DNS_QF_QuerySequentially)),
			DomainNeeded:     types.BoolValue(b(s.DNS_QF_RequireDomain)),
			NoResolv:         types.BoolValue(b(s.DNS_QF_DoNotForwardSystemDNS)),
			NoPrivateReverse: types.BoolValue(b(s.DNS_QF_DoNotForwardPrivateReverseLookup)),
			AddMac:           types.StringValue(s.DNS_QF_AddMac.String()),
			AddSubnet:        types.BoolValue(b(s.DNS_QF_AddSubnet)),
			StripSubnet:      types.BoolValue(b(s.DNS_QF_StripSubnet)),
		},
		DHCP: &settingsDHCPModel{
			NoInterfaces:   tools.StringSliceToSet(h.InterfaceNoDhcp),
			FQDN:           types.BoolValue(b(h.FQDN)),
			Domain:         types.StringValue(h.DefaultDomain),
			Local:          types.BoolValue(b(h.LocalDomain)),
			LeaseMax:       tools.StringToInt64Null(h.MaxLeases),
			Authoritative:  types.BoolValue(b(h.Authoritative)),
			ReplyDelay:     tools.StringToInt64Null(h.ReplyDelay),
			DefaultFWRules: types.BoolValue(b(h.RegisterFirewallRules)),
			EnableRA:       types.BoolValue(b(h.RouterAdvertisements)),
			HostPing:       types.BoolValue(b(h.HostPing)),
			DisableHASync:  types.BoolValue(b(h.DisableHASync)),
			LogDHCP:        types.BoolValue(b(h.LogDhcp)),
			LogQuiet:       types.BoolValue(b(h.LogQuiet)),
		},
		Legacy: &settingsLegacyModel{
			RegisterDHCPLeases: types.BoolValue(b(s.Legacy_RegisterISCDhcp4Leases)),
			DHCPDomainOverride: types.StringValue(s.Legacy_DhcpDomainOverride),
			RegisterDHCPStatic: types.BoolValue(b(s.Legacy_RegisterDhcpStaticMappings)),
			PreferDHCP:         types.BoolValue(b(s.Legacy_PreferDhcp)),
		},
		Id: types.StringValue(settingsID),
	}
}
