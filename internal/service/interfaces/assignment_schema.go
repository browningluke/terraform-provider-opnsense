package interfaces

import (
	"regexp"
	"sort"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/interfaces"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/browningluke/terraform-provider-opnsense/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	assignmentDescrRegex = regexp.MustCompile(`^[a-zA-Z_0-9]{0,255}$`)
	hexIdRegex           = regexp.MustCompile(`^0x[a-fA-F0-9]{0,30}$`)
	// OPNsense stores the newer hex IDs as integers and renders them back with
	// "0x%x", so only the lowercase form without leading zeros round-trips. "" clears.
	canonicalHexIdRegex = regexp.MustCompile(`^(0x(0|[1-9a-f][0-9a-f]{0,29}))?$`)
)

// dhcp6IaPdLenValues maps the delegated prefix length to the option key OPNsense stores.
var dhcp6IaPdLenValues = func() map[string]string {
	m := map[string]string{"none": "none"}
	for k := int64(0); k <= 16; k++ {
		m[tools.Int64ToString(64-k)] = tools.Int64ToString(k)
	}
	return m
}()

// assignmentResourceModel describes the resource data model.
type assignmentResourceModel struct {
	Device           types.String `tfsdk:"device"`
	Description      types.String `tfsdk:"description"`
	Enabled          types.Bool   `tfsdk:"enabled"`
	Lock             types.Bool   `tfsdk:"lock"`
	BlockPrivate     types.Bool   `tfsdk:"block_private"`
	BlockBogons      types.Bool   `tfsdk:"block_bogons"`
	SpoofMac         types.String `tfsdk:"spoof_mac"`
	Promiscuous      types.Bool   `tfsdk:"promiscuous"`
	MTU              types.Int64  `tfsdk:"mtu"`
	MSS              types.Int64  `tfsdk:"mss"`
	GatewayInterface types.Bool   `tfsdk:"gateway_interface"`
	IPv4Type         types.String `tfsdk:"ipv4_type"`
	IPv4Address      types.String `tfsdk:"ipv4_address"`
	IPv4Gateway      types.String `tfsdk:"ipv4_gateway"`
	IPv6Type         types.String `tfsdk:"ipv6_type"`
	IPv6Address      types.String `tfsdk:"ipv6_address"`
	IPv6Gateway      types.String `tfsdk:"ipv6_gateway"`
	DhcpHostname     types.String `tfsdk:"dhcp_hostname"`
	Track6Interface  types.String `tfsdk:"track6_interface"`
	Track6PrefixId   types.String `tfsdk:"track6_prefix_id"`

	Media                         types.String `tfsdk:"media"`
	HwSettingsOverwrite           types.Bool   `tfsdk:"hw_settings_overwrite"`
	DisableChecksumOffloading     types.Bool   `tfsdk:"disable_checksum_offloading"`
	DisableSegmentationOffloading types.Bool   `tfsdk:"disable_segmentation_offloading"`
	DisableLargeReceiveOffloading types.Bool   `tfsdk:"disable_large_receive_offloading"`
	VlanHwFilter                  types.String `tfsdk:"vlan_hw_filter"`
	DhcpAliasAddress              types.String `tfsdk:"dhcp_alias_address"`
	DhcpAliasSubnet               types.Int64  `tfsdk:"dhcp_alias_subnet"`
	DhcpRejectFrom                types.Set    `tfsdk:"dhcp_reject_from"`
	DhcpHonourMtu                 types.Bool   `tfsdk:"dhcp_honour_mtu"`
	DhcpVlanPriority              types.Int64  `tfsdk:"dhcp_vlan_priority"`
	DhcpSendOptions               types.String `tfsdk:"dhcp_send_options"`
	DhcpRequestOptions            types.String `tfsdk:"dhcp_request_options"`
	Dhcp6VlanPriority             types.Int64  `tfsdk:"dhcp6_vlan_priority"`
	Dhcp6IaPdLen                  types.String `tfsdk:"dhcp6_ia_pd_len"`
	Dhcp6PrefixOnly               types.Bool   `tfsdk:"dhcp6_prefix_only"`
	Dhcp6RequestDns               types.Bool   `tfsdk:"dhcp6_request_dns"`
	Dhcp6InformationOnly          types.Bool   `tfsdk:"dhcp6_information_only"`
	Dhcp6IaPdSendHint             types.Bool   `tfsdk:"dhcp6_ia_pd_send_hint"`
	Dhcp6RapidCommit              types.Bool   `tfsdk:"dhcp6_rapid_commit"`
	Dhcp6PrefixId                 types.String `tfsdk:"dhcp6_prefix_id"`
	Dhcp6InterfaceId              types.String `tfsdk:"dhcp6_interface_id"`
	Dhcp6AssocPd                  types.Int64  `tfsdk:"dhcp6_assoc_pd"`
	Dhcp6SendOptions              types.String `tfsdk:"dhcp6_send_options"`
	Dhcp6RequestOptions           types.String `tfsdk:"dhcp6_request_options"`
	Prefix6rd                     types.String `tfsdk:"prefix_6rd"`
	Gateway6rd                    types.String `tfsdk:"gateway_6rd"`
	Prefix6rdV4Plen               types.Int64  `tfsdk:"prefix_6rd_v4plen"`
	Prefix6rdV4Addr               types.String `tfsdk:"prefix_6rd_v4addr"`
	Track6InterfaceId             types.String `tfsdk:"track6_interface_id"`
	Track6PrefixRange             types.Int64  `tfsdk:"track6_prefix_range"`
	Track6AssocPd                 types.Int64  `tfsdk:"track6_assoc_pd"`
	Dhcpd6Track6AllowOverride     types.Bool   `tfsdk:"dhcpd6_track6_allow_override"`

	Id types.String `tfsdk:"id"`
}

func assignmentResourceSchema() schema.Schema {
	optBool := func(desc string, def bool) schema.BoolAttribute {
		return schema.BoolAttribute{MarkdownDescription: desc, Optional: true, Computed: true, Default: booldefault.StaticBool(def)}
	}
	optString := func(desc string, v ...validator.String) schema.StringAttribute {
		return schema.StringAttribute{MarkdownDescription: desc, Optional: true, Validators: v}
	}
	optSize := func(desc string) schema.Int64Attribute {
		return schema.Int64Attribute{
			MarkdownDescription: desc + " Set to `-1` to use the device default. Defaults to `-1`.",
			Optional:            true,
			Computed:            true,
			Default:             int64default.StaticInt64(-1),
			Validators: []validator.Int64{
				int64validator.Any(int64validator.OneOf(-1), int64validator.Between(576, 65535)),
			},
		}
	}

	// Attributes added after the first release are Optional+Computed with no
	// default, so existing configurations keep the firewall's value.
	const keep = " Unset keeps the firewall's value."
	keepStringPlan := []planmodifier.String{stringplanmodifier.UseStateForUnknown()}
	keepBool := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{MarkdownDescription: desc + keep, Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}}
	}
	keepString := func(desc string, v ...validator.String) schema.StringAttribute {
		return schema.StringAttribute{MarkdownDescription: desc + keep + " `\"\"` clears it.", Optional: true, Computed: true,
			PlanModifiers: keepStringPlan, Validators: v}
	}
	keepInt := func(desc string, v validator.Int64) schema.Int64Attribute {
		return schema.Int64Attribute{MarkdownDescription: desc + keep + " `-1` clears it.", Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			Validators:    []validator.Int64{int64validator.Any(int64validator.OneOf(-1), v)}}
	}
	hexId := stringvalidator.RegexMatches(canonicalHexIdRegex, "must be a lowercase hex value without leading zeros, e.g. 0x0, 0x1 or 0xff, or \"\"")

	return schema.Schema{
		MarkdownDescription: "Assigns a network device (NIC, VLAN, WireGuard `wgX`, bridge, LAGG, ...) to a logical interface (`optN`) and configures it (Interfaces > Assignments). Requires OPNsense 26.7.7 or later.\n\n" +
			"~> **Warning:** every change runs a full interface apply on the firewall. Changing the interface you reach the API through can cut off Terraform mid-apply. " +
			"Deleting an assignment also deletes firewall/NAT rules that reference only that interface.\n\n" +
			"Only static, DHCP and track/SLAAC-style addressing are modelled; settings not exposed here are left untouched on update.\n\n" +
			"The hardware, DHCP, DHCPv6, 6rd and track6 attributes keep the firewall's value when unset. Set a text attribute among them to `\"\"`, a number to `-1` or `dhcp_reject_from` to `[]` to clear it.",
		Version: 1,

		Attributes: map[string]schema.Attribute{
			"device": schema.StringAttribute{
				MarkdownDescription: "Device name to connect this interface to, e.g. `igc2`, `vlan0.10` (reference `opnsense_interfaces_vlan.device` only when you set that name explicitly; auto-generated names are not exposed), `wg0` (see `opnsense_wireguard_server.device`). A device can only be assigned once.",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "You may enter a description here for your reference (not parsed). This is the interface name shown throughout the UI, e.g. `IOT`. Letters, digits and `_` only; must be unique. When unset, OPNsense shows the identifier (e.g. `OPT3`).",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(assignmentDescrRegex, "may only contain letters, digits and underscores"),
				},
			},
			"enabled": optBool("Enable this interface. Defaults to `true`.", true),
			"lock": optBool("Prevent interface removal. The provider clears the lock itself before destroying. "+
				"Defaults to `false` (OPNsense's UI defaults to `true`).", false),
			"block_private":     optBool("When set, this option blocks traffic from IP addresses that are reserved for private networks as per RFC 1918 as well as loopback, link-local and Carrier-grade NAT addresses. This option should only be set for WAN interfaces that use the public IP address space. Defaults to `false`.", false),
			"block_bogons":      optBool("When set, this option blocks traffic from IP addresses that are reserved (but not RFC 1918) or not yet assigned by IANA. Bogons are prefixes that should never appear in the Internet routing table, and obviously should not appear as the source address in any packets you receive. Defaults to `false`.", false),
			"promiscuous":       optBool("Put interface into permanently promiscuous mode. Only to be used for specific usecases requiring the interface to receive all packets being received. When unsure, leave this disabled. Defaults to `false`.", false),
			"gateway_interface": optBool("If the destination is directly reachable via an interface requiring no intermediary system to act as a gateway, you can select this option which allows dynamic gateways to be created without direct target addresses. Some tunnel types support this. Useful for VPN interfaces such as WireGuard. Defaults to `false`.", false),
			"spoof_mac": optString("This field can be used to spoof the MAC address of the interface. Enter a MAC address in the following format: `xx:xx:xx:xx:xx:xx` or leave blank if unsure. This may only be required e.g. with certain cable connections on a WAN interface. When used on a single VLAN interface the setting \"Promiscuous mode\" (`promiscuous`) is required for this to work. Alternatively, the parent interface MAC can be spoofed applying the MAC address to all attached VLAN children automatically.",
				stringvalidator.RegexMatches(regexp.MustCompile(`^([0-9a-fA-F]{2}:){5}[0-9a-fA-F]{2}$`), "must be a MAC address")),
			"mtu": optSize("If you leave this field blank, the adapter's default MTU will be used. This is typically 1500 bytes but can vary in some circumstances. Accepts `576` to `65535`."),
			"mss": optSize("If you enter a value in this field, then MSS clamping for TCP connections to the value entered above minus 40 (IPv4) or 60 (IPv6) will be in effect (TCP/IP header size). Accepts `576` to `65535`."),
			"ipv4_type": optString("The primary type for this interface for IPv4 communication. This resource supports `staticv4` or `dhcp`. Leave unset for none.",
				stringvalidator.OneOf("staticv4", "dhcp")),
			"ipv4_address": optString("IPv4 address in CIDR notation, e.g. `10.10.0.1/24`. Required when `ipv4_type` is `staticv4`."),
			"ipv4_gateway": optString("Select a gateway from the list to reply the incoming packets to the proper next hop on their way back and apply source NAT when configured. This is typically disabled for LAN type interfaces. Takes a gateway name, e.g. `opnsense_gateway.wan2.name`. " +
				"Note: a gateway references its interface, so setting both creates a cycle; prefer `opnsense_gateway.upstream`."),
			"ipv6_type": optString("The primary type for this interface for IPv6 communication. This resource supports `staticv6`, `dhcp6`, `slaac`, `linklocal`, `idassoc6`, `track6` or `6rd`. Leave unset for none.",
				stringvalidator.OneOf("staticv6", "dhcp6", "slaac", "linklocal", "idassoc6", "track6", "6rd")),
			"ipv6_address":     optString("IPv6 address in CIDR notation. Required when `ipv6_type` is `staticv6`."),
			"ipv6_gateway":     optString("Select a gateway from the list to reply the incoming packets to the proper next hop on their way back. This is typically disabled for LAN type interfaces. Takes a gateway name."),
			"dhcp_hostname":    optString("The value in this field is sent as the DHCP client identifier and hostname when requesting a DHCP lease. Some ISPs may require this (for client identification). Used when `ipv4_type` is `dhcp`."),
			"track6_interface": optString("This selects the dynamic IPv6 WAN interface to track for configuration. Used when `ipv6_type` is `idassoc6` or `track6`, e.g. `wan`."),
			"track6_prefix_id": optString("The value in this field is the delegated hexadecimal IPv6 prefix ID. This determines the configurable /64 network ID based on the dynamic IPv6 connection. Give it as a hex value, e.g. `0x1`.",
				stringvalidator.RegexMatches(hexIdRegex, "must be a hex value like 0x1")),
			"media":                            keepString("Media (speed and duplex) for this device, as offered by OPNsense (e.g. `autoselect`). Empty is the default (no preference, typically autoselect)."),
			"hw_settings_overwrite":            keepBool("Overwrite custom interface hardware settings with settings specified below (`disable_*_offloading`, `vlan_hw_filter`). OPNsense defaults to `false`."),
			"disable_checksum_offloading":      keepBool("Checking this option will disable hardware checksum offloading. Checksum offloading is broken in some hardware, particularly some Realtek cards. Rarely, drivers may have problems with checksum offloading and some specific NICs. Needs `hw_settings_overwrite`. OPNsense defaults to `false`."),
			"disable_segmentation_offloading":  keepBool("Checking this option will disable hardware TCP segmentation offloading (TSO, TSO4, TSO6). This offloading is broken in some hardware drivers, and may impact performance with some specific NICs. Needs `hw_settings_overwrite`. OPNsense defaults to `false`."),
			"disable_large_receive_offloading": keepBool("Checking this option will disable hardware large receive offloading (LRO). This offloading is broken in some hardware drivers, and may impact performance with some specific NICs. Needs `hw_settings_overwrite`. OPNsense defaults to `false`."),
			"vlan_hw_filter":                   vlanHwFilterAttribute("Set usage of VLAN hardware filtering. This hardware acceleration may be broken in a particular device driver, or may impact performance. One of `enabled`, `disabled` or `default` (leave the driver default). Needs `hw_settings_overwrite`. OPNsense defaults to `enabled`." + keep),
			"dhcp_alias_address":               keepString("The value in this field is used as a fixed alias IPv4 address by the DHCP client.", validators.IpOrCIDR()),
			"dhcp_alias_subnet":                keepInt("The value in this field is used as a fixed alias IPv4 subnet by the DHCP client. Accepts `1` to `32`.", int64validator.Between(1, 32)),
			"dhcp_reject_from": schema.SetAttribute{
				MarkdownDescription: "If there are certain upstream DHCP servers that should be ignored, place the IP addresses of the DHCP servers to be ignored here. This is useful for rejecting leases from cable modems that offer private IPs when they lose upstream sync. `[]` clears the list." + keep,
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				PlanModifiers:       []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
			},
			"dhcp_honour_mtu":      keepBool("An ISP may incorrectly set an MTU value which can cause intermittent network disruption. By default this value will be ignored. Setting this option will allow to apply the MTU supplied by the ISP instead. OPNsense defaults to `false`."),
			"dhcp_vlan_priority":   keepInt("Certain ISPs may require that DHCPv4 requests are sent with a specific VLAN priority (PCP, `0` to `7`). Empty means disabled.", int64validator.Between(0, 7)),
			"dhcp_send_options":    keepString("Options to send to the server, one per line."),
			"dhcp_request_options": keepString("Options to request from the server, one per line."),
			"dhcp6_vlan_priority":  keepInt("Certain ISPs may require that DHCPv6 requests are sent with a specific VLAN priority (PCP, `0` to `7`). Empty means disabled.", int64validator.Between(0, 7)),
			"dhcp6_ia_pd_len": schema.StringAttribute{
				MarkdownDescription: "The value in this field is the delegated prefix length provided by the DHCPv6 server: `48` to `64`, or `none`. Only stored when `ipv6_type` is `dhcp6`. OPNsense defaults to `64`." + keep,
				Optional:            true, Computed: true, PlanModifiers: keepStringPlan,
				Validators: []validator.String{stringvalidator.OneOf(dhcp6IaPdLenNames()...)},
			},
			"dhcp6_prefix_only":            keepBool("Only request an IPv6 prefix; do not request an IPv6 address. OPNsense defaults to `false`."),
			"dhcp6_request_dns":            keepBool("Request DNS configuration from the server. Only stored when `ipv6_type` is `dhcp6`. A DHCPv6 interface created through the API gets `false`."),
			"dhcp6_information_only":       keepBool("Prevent asking for an IPv6 address, only request configuration parameters like DNS etc. OPNsense defaults to `false`."),
			"dhcp6_ia_pd_send_hint":        keepBool("Send an IPv6 prefix hint to indicate the desired prefix size for delegation. OPNsense defaults to `false`."),
			"dhcp6_rapid_commit":           keepBool("Send a rapid-commit option in solicit messages and wait for an immediate reply instead of advertisements. OPNsense defaults to `false`."),
			"dhcp6_prefix_id":              keepString("The value in this field is the delegated hexadecimal IPv6 prefix ID. This determines the configurable /64 network ID based on the dynamic IPv6 connection. Lowercase hex without leading zeros, e.g. `0x1`.", hexId),
			"dhcp6_interface_id":           keepString("The value in this field is the numeric IPv6 interface ID used to construct the lower part of the resulting IPv6 prefix address. Setting a hex value will use that fixed value in its lower address part. Please note the maximum usable value is 0x7fffffffffffffff due to a PHP integer restriction. Lowercase hex without leading zeros.", hexId),
			"dhcp6_assoc_pd":               keepInt("The ID to use for prefix request identity association if required to be non-standard.", int64validator.AtLeast(0)),
			"dhcp6_send_options":           keepString("Options to send to the server, one per line."),
			"dhcp6_request_options":        keepString("Options to request from the server, one per line."),
			"prefix_6rd":                   keepString("The value in this field is the 6RD IPv6 prefix assigned by your ISP. e.g. `2001:db8::/32`.", validators.CIDR()),
			"gateway_6rd":                  keepString("The value in this field is 6RD IPv4 gateway address assigned by your ISP.", validators.IpOrCIDR()),
			"prefix_6rd_v4plen":            keepInt("The value in this field is the 6RD IPv4 prefix length. A value of 0 means we embed the entire IPv4 address in the 6RD prefix.", int64validator.Between(0, 32)),
			"prefix_6rd_v4addr":            keepString("The value in this field is the 6RD IPv4 prefix address. Optionally overrides the automatic detection.", validators.IpOrCIDR()),
			"track6_interface_id":          keepString("The value in this field is the numeric IPv6 interface ID used to construct the lower part of the resulting IPv6 prefix address. Setting a hex value will use that fixed value in its lower address part. Please note the maximum usable value is 0x7fffffffffffffff due to a PHP integer restriction. Lowercase hex without leading zeros.", hexId),
			"track6_prefix_range":          keepInt("The value in this field is the length of the reserved prefix range for downstream prefix delegation. The range starts at the given prefix ID. The default is to only reserve the given prefix ID.", int64validator.AtLeast(1)),
			"track6_assoc_pd":              keepInt("The ID to use for prefix request identity association if required to be non-standard.", int64validator.AtLeast(0)),
			"dhcpd6_track6_allow_override": keepBool("If this option is set, you will be able to manually set the DHCPv6 and Router Advertisements service for this interface. Use with care. OPNsense defaults to `false`."),
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Technical identifier of the interface, used by hasync for example. Assigned by OPNsense, e.g. `opt3`. Use this wherever an interface is expected (firewall rules, gateways, DHCP).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func assignmentDataSourceSchema() dschema.Schema {
	ds := tools.DataSourceSchemaFromResource(assignmentResourceSchema(), "id")
	ds.MarkdownDescription = "Reads an interface assignment by identifier (e.g. `wan`, `lan`, `opt3`). Requires OPNsense 26.7.7 or later."
	return ds
}

func dhcp6IaPdLenNames() []string {
	names := make([]string, 0, len(dhcp6IaPdLenValues))
	for n := range dhcp6IaPdLenValues {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// keepBoolString sends a new attribute only when it is known, so a create
// leaves OPNsense's default in place (the client omits "").
func keepBoolString(v types.Bool) string {
	if v.IsNull() || v.IsUnknown() {
		return ""
	}
	return tools.BoolToString(v.ValueBool())
}

// The client types the other new fields as pointers: nil (null, or unknown
// because unset on create) leaves the OPNsense value alone, "", -1 or [] clears it.

func strPtr(v types.String) *string {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	return v.ValueStringPointer()
}

func selectedMapPtr(v types.String) *api.SelectedMap {
	return (*api.SelectedMap)(strPtr(v))
}

func int64Ptr(v types.Int64) *string {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	s := tools.Int64ToStringNegative(v.ValueInt64())
	return &s
}

func int64SelectedMapPtr(v types.Int64) *api.SelectedMap {
	return (*api.SelectedMap)(int64Ptr(v))
}

func setPtr(v types.Set) *api.SelectedMapList {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	l := api.SelectedMapList(tools.SetToStringSlice(v))
	return &l
}

func deref[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}

func convertAssignmentSchemaToStruct(d *assignmentResourceModel) (*interfaces.Assignment, error) {
	return &interfaces.Assignment{
		Description:      d.Description.ValueString(),
		Device:           api.SelectedMap(d.Device.ValueString()),
		Enable:           tools.BoolToString(d.Enabled.ValueBool()),
		Lock:             tools.BoolToString(d.Lock.ValueBool()),
		BlockPrivate:     tools.BoolToString(d.BlockPrivate.ValueBool()),
		BlockBogons:      tools.BoolToString(d.BlockBogons.ValueBool()),
		SpoofMac:         d.SpoofMac.ValueString(),
		Promiscuous:      tools.BoolToString(d.Promiscuous.ValueBool()),
		MTU:              tools.Int64ToStringNegative(d.MTU.ValueInt64()),
		MSS:              tools.Int64ToStringNegative(d.MSS.ValueInt64()),
		GatewayInterface: tools.BoolToString(d.GatewayInterface.ValueBool()),
		IPv4Type:         api.SelectedMap(d.IPv4Type.ValueString()),
		IPv4Address:      d.IPv4Address.ValueString(),
		Gateway:          api.SelectedMap(d.IPv4Gateway.ValueString()),
		IPv6Type:         api.SelectedMap(d.IPv6Type.ValueString()),
		IPv6Address:      d.IPv6Address.ValueString(),
		GatewayV6:        api.SelectedMap(d.IPv6Gateway.ValueString()),
		DhcpHostname:     d.DhcpHostname.ValueString(),
		Track6Interface:  api.SelectedMap(d.Track6Interface.ValueString()),
		Track6PrefixId:   d.Track6PrefixId.ValueString(),

		Media:                         selectedMapPtr(d.Media),
		HwSettingsOverwrite:           keepBoolString(d.HwSettingsOverwrite),
		DisableChecksumOffloading:     keepBoolString(d.DisableChecksumOffloading),
		DisableSegmentationOffloading: keepBoolString(d.DisableSegmentationOffloading),
		DisableLargeReceiveOffloading: keepBoolString(d.DisableLargeReceiveOffloading),
		DisableVlanHwFilter:           api.SelectedMap(toWire(vlanHwFilterValues, d.VlanHwFilter.ValueString())),
		AliasAddress:                  strPtr(d.DhcpAliasAddress),
		AliasSubnet:                   int64Ptr(d.DhcpAliasSubnet),
		DhcpRejectFrom:                setPtr(d.DhcpRejectFrom),
		DhcpHonourMtu:                 keepBoolString(d.DhcpHonourMtu),
		DhcpVlanPrio:                  int64SelectedMapPtr(d.DhcpVlanPriority),
		DhcpSendOptions:               strPtr(d.DhcpSendOptions),
		DhcpRequestOptions:            strPtr(d.DhcpRequestOptions),
		Dhcp6VlanPrio:                 int64SelectedMapPtr(d.Dhcp6VlanPriority),
		Dhcp6IaPdLen:                  api.SelectedMap(toWire(dhcp6IaPdLenValues, d.Dhcp6IaPdLen.ValueString())),
		Dhcp6PrefixOnly:               keepBoolString(d.Dhcp6PrefixOnly),
		Dhcp6RequestDns:               keepBoolString(d.Dhcp6RequestDns),
		Dhcp6InformationOnly:          keepBoolString(d.Dhcp6InformationOnly),
		Dhcp6IaPdSendHint:             keepBoolString(d.Dhcp6IaPdSendHint),
		Dhcp6RapidCommit:              keepBoolString(d.Dhcp6RapidCommit),
		Dhcp6PrefixId:                 strPtr(d.Dhcp6PrefixId),
		Dhcp6Ifid:                     strPtr(d.Dhcp6InterfaceId),
		Dhcp6AssocPd:                  int64Ptr(d.Dhcp6AssocPd),
		Dhcp6SendOptions:              strPtr(d.Dhcp6SendOptions),
		Dhcp6RequestOptions:           strPtr(d.Dhcp6RequestOptions),
		Prefix6rd:                     strPtr(d.Prefix6rd),
		Gateway6rd:                    strPtr(d.Gateway6rd),
		Prefix6rdV4Plen:               int64Ptr(d.Prefix6rdV4Plen),
		Prefix6rdV4Addr:               strPtr(d.Prefix6rdV4Addr),
		Track6Ifid:                    strPtr(d.Track6InterfaceId),
		Track6PrefixRange:             int64Ptr(d.Track6PrefixRange),
		Track6AssocPd:                 int64Ptr(d.Track6AssocPd),
		Dhcpd6Track6AllowOverride:     keepBoolString(d.Dhcpd6Track6AllowOverride),
	}, nil
}

func convertAssignmentStructToSchema(d *interfaces.Assignment) (*assignmentResourceModel, error) {
	return &assignmentResourceModel{
		Device:           types.StringValue(d.Device.String()),
		Description:      tools.StringOrNull(d.Description),
		Enabled:          types.BoolValue(tools.StringToBool(d.Enable)),
		Lock:             types.BoolValue(tools.StringToBool(d.Lock)),
		BlockPrivate:     types.BoolValue(tools.StringToBool(d.BlockPrivate)),
		BlockBogons:      types.BoolValue(tools.StringToBool(d.BlockBogons)),
		SpoofMac:         tools.StringOrNull(d.SpoofMac),
		Promiscuous:      types.BoolValue(tools.StringToBool(d.Promiscuous)),
		MTU:              types.Int64Value(tools.StringToInt64(d.MTU)),
		MSS:              types.Int64Value(tools.StringToInt64(d.MSS)),
		GatewayInterface: types.BoolValue(tools.StringToBool(d.GatewayInterface)),
		IPv4Type:         tools.StringOrNull(d.IPv4Type.String()),
		IPv4Address:      tools.StringOrNull(d.IPv4Address),
		IPv4Gateway:      tools.StringOrNull(d.Gateway.String()),
		IPv6Type:         tools.StringOrNull(d.IPv6Type.String()),
		IPv6Address:      tools.StringOrNull(d.IPv6Address),
		IPv6Gateway:      tools.StringOrNull(d.GatewayV6.String()),
		DhcpHostname:     tools.StringOrNull(d.DhcpHostname),
		Track6Interface:  tools.StringOrNull(d.Track6Interface.String()),
		Track6PrefixId:   tools.StringOrNull(d.Track6PrefixId),

		Media:                         types.StringValue(string(deref(d.Media))),
		HwSettingsOverwrite:           types.BoolValue(tools.StringToBool(d.HwSettingsOverwrite)),
		DisableChecksumOffloading:     types.BoolValue(tools.StringToBool(d.DisableChecksumOffloading)),
		DisableSegmentationOffloading: types.BoolValue(tools.StringToBool(d.DisableSegmentationOffloading)),
		DisableLargeReceiveOffloading: types.BoolValue(tools.StringToBool(d.DisableLargeReceiveOffloading)),
		VlanHwFilter:                  types.StringValue(fromWire(vlanHwFilterValues, d.DisableVlanHwFilter.String())),
		DhcpAliasAddress:              types.StringValue(deref(d.AliasAddress)),
		DhcpAliasSubnet:               types.Int64Value(tools.StringToInt64(deref(d.AliasSubnet))),
		DhcpRejectFrom:                tools.StringSliceToSet(deref(d.DhcpRejectFrom)),
		DhcpHonourMtu:                 types.BoolValue(tools.StringToBool(d.DhcpHonourMtu)),
		DhcpVlanPriority:              types.Int64Value(tools.StringToInt64(string(deref(d.DhcpVlanPrio)))),
		DhcpSendOptions:               types.StringValue(deref(d.DhcpSendOptions)),
		DhcpRequestOptions:            types.StringValue(deref(d.DhcpRequestOptions)),
		Dhcp6VlanPriority:             types.Int64Value(tools.StringToInt64(string(deref(d.Dhcp6VlanPrio)))),
		Dhcp6IaPdLen:                  types.StringValue(fromWire(dhcp6IaPdLenValues, d.Dhcp6IaPdLen.String())),
		Dhcp6PrefixOnly:               types.BoolValue(tools.StringToBool(d.Dhcp6PrefixOnly)),
		Dhcp6RequestDns:               types.BoolValue(tools.StringToBool(d.Dhcp6RequestDns)),
		Dhcp6InformationOnly:          types.BoolValue(tools.StringToBool(d.Dhcp6InformationOnly)),
		Dhcp6IaPdSendHint:             types.BoolValue(tools.StringToBool(d.Dhcp6IaPdSendHint)),
		Dhcp6RapidCommit:              types.BoolValue(tools.StringToBool(d.Dhcp6RapidCommit)),
		Dhcp6PrefixId:                 types.StringValue(deref(d.Dhcp6PrefixId)),
		Dhcp6InterfaceId:              types.StringValue(deref(d.Dhcp6Ifid)),
		Dhcp6AssocPd:                  types.Int64Value(tools.StringToInt64(deref(d.Dhcp6AssocPd))),
		Dhcp6SendOptions:              types.StringValue(deref(d.Dhcp6SendOptions)),
		Dhcp6RequestOptions:           types.StringValue(deref(d.Dhcp6RequestOptions)),
		Prefix6rd:                     types.StringValue(deref(d.Prefix6rd)),
		Gateway6rd:                    types.StringValue(deref(d.Gateway6rd)),
		Prefix6rdV4Plen:               types.Int64Value(tools.StringToInt64(deref(d.Prefix6rdV4Plen))),
		Prefix6rdV4Addr:               types.StringValue(deref(d.Prefix6rdV4Addr)),
		Track6InterfaceId:             types.StringValue(deref(d.Track6Ifid)),
		Track6PrefixRange:             types.Int64Value(tools.StringToInt64(deref(d.Track6PrefixRange))),
		Track6AssocPd:                 types.Int64Value(tools.StringToInt64(deref(d.Track6AssocPd))),
		Dhcpd6Track6AllowOverride:     types.BoolValue(tools.StringToBool(d.Dhcpd6Track6AllowOverride)),
	}, nil
}
