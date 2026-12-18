package interfaces

import (
	"regexp"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/interfaces"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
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
)

// OPNsense stores the hex IDs as integers and renders them back with "0x%x",
// so only the canonical lowercase form without leading zeros round-trips.
var assignmentHexIdValidator = stringvalidator.RegexMatches(
	regexp.MustCompile(`^0x(0|[1-9a-f][0-9a-f]{0,29})$`),
	"must be a lowercase hex value without leading zeros, e.g. 0x0, 0x1 or 0xff",
)

var assignmentVlanPriorityValidator = int64validator.Between(-1, 7)

// The attributes below were added after the resource was first released. They
// are Optional+Computed without a schema default: when unset, the plan keeps the
// value from state (refreshed from OPNsense), so upgrading the provider never
// resets settings made in the web UI. A new interface gets the create default.
const assignmentKeepNote = " When unset, Terraform keeps the value configured in OPNsense; a new interface gets "

func assignmentOptionalBool(description string, def bool) schema.BoolAttribute {
	defStr := "false"
	if def {
		defStr = "true"
	}
	return schema.BoolAttribute{
		MarkdownDescription: description + assignmentKeepNote + "`" + defStr + "`.",
		Optional:            true,
		Computed:            true,
		PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
	}
}

func assignmentOptionalInt(description string, validators ...validator.Int64) schema.Int64Attribute {
	return schema.Int64Attribute{
		MarkdownDescription: description + " Set to `-1` to leave unset." + assignmentKeepNote + "`-1`.",
		Optional:            true,
		Computed:            true,
		PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
		Validators:          validators,
	}
}

func assignmentOptionalString(description, def string, validators ...validator.String) schema.StringAttribute {
	shown := "`\"\"`"
	if def != "" {
		shown = "`" + def + "`"
	}
	return schema.StringAttribute{
		MarkdownDescription: description + assignmentKeepNote + shown + ".",
		Optional:            true,
		Computed:            true,
		PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		Validators:          validators,
	}
}

// assignmentBool, assignmentInt and assignmentString convert a planned value,
// falling back to the create default while it is still unknown.
func assignmentBool(v types.Bool, def bool) string {
	if v.IsUnknown() || v.IsNull() {
		return tools.BoolToString(def)
	}
	return tools.BoolToString(v.ValueBool())
}

func assignmentInt(v types.Int64) string {
	if v.IsUnknown() || v.IsNull() {
		return ""
	}
	return tools.Int64ToStringNegative(v.ValueInt64())
}

func assignmentString(v types.String, def string) string {
	if v.IsUnknown() || v.IsNull() {
		return def
	}
	return v.ValueString()
}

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
	DisableVlanHwFilter           types.String `tfsdk:"disable_vlan_hw_filter"`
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

	return schema.Schema{
		MarkdownDescription: "Assigns a network device (NIC, VLAN, WireGuard `wgX`, bridge, LAGG, ...) to a logical interface (`optN`) and configures it (Interfaces > Assignments). Requires OPNsense 26.7.7 or later.\n\n" +
			"~> **Warning:** every change runs a full interface apply on the firewall. Changing the interface you reach the API through can cut off Terraform mid-apply. " +
			"Deleting an assignment also deletes firewall/NAT rules that reference only that interface.\n\n" +
			"Only static, DHCP and track/SLAAC-style addressing are modelled; settings not exposed here are left untouched on update.",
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
			"media":                            assignmentOptionalString("Media type (speed and duplex) as `<media>\\t<mediaopt>`, as offered by OPNsense for this device. Leave unset for the default (typically autoselect).", ""),
			"hw_settings_overwrite":            assignmentOptionalBool("When enabled, the global hardware offloading settings are overwritten with the settings of this interface.", false),
			"disable_checksum_offloading":      assignmentOptionalBool("When enabled, hardware checksum offloading is disabled for this interface (requires `hw_settings_overwrite`).", false),
			"disable_segmentation_offloading":  assignmentOptionalBool("When enabled, hardware TCP segmentation offloading (TSO) is disabled for this interface (requires `hw_settings_overwrite`).", false),
			"disable_large_receive_offloading": assignmentOptionalBool("When enabled, hardware large receive offloading (LRO) is disabled for this interface (requires `hw_settings_overwrite`).", false),
			"disable_vlan_hw_filter":           assignmentOptionalString("VLAN hardware filtering for this interface (requires `hw_settings_overwrite`): `0` enables it, `1` disables it, `2` leaves the driver default.", "0", stringvalidator.OneOf("0", "1", "2")),
			"dhcp_alias_address":               assignmentOptionalString("Fixed alias IPv4 address used by the DHCP client.", ""),
			"dhcp_alias_subnet":                assignmentOptionalInt("Fixed alias IPv4 subnet (prefix length) used by the DHCP client.", int64validator.Any(int64validator.OneOf(-1), int64validator.Between(1, 32))),
			"dhcp_reject_from": schema.SetAttribute{
				MarkdownDescription: "Set of upstream DHCP server IP addresses whose leases are ignored." + assignmentKeepNote + "`[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				PlanModifiers:       []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
			},
			"dhcp_honour_mtu":      assignmentOptionalBool("When enabled, the MTU supplied by the ISP over DHCP is applied instead of ignored.", false),
			"dhcp_vlan_priority":   assignmentOptionalInt("VLAN priority (PCP, `0`-`7`) to send DHCPv4 requests with. `-1` disables it.", assignmentVlanPriorityValidator),
			"dhcp_send_options":    assignmentOptionalString("DHCPv4 options to send to the server, one per line.", ""),
			"dhcp_request_options": assignmentOptionalString("DHCPv4 options to request from the server, one per line.", ""),
			"dhcp6_vlan_priority":  assignmentOptionalInt("VLAN priority (PCP, `0`-`7`) to send DHCPv6 requests with. `-1` disables it.", assignmentVlanPriorityValidator),
			"dhcp6_ia_pd_len": assignmentOptionalString("Delegated prefix length requested from the DHCPv6 server, as the OPNsense option value: `0` = /64, `1` = /63, ... `8` = /56, ... `16` = /48, or `none`. Only stored for `ipv6_type = \"dhcp6\"`.", "0", stringvalidator.OneOf(
				"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15", "16", "none")),
			"dhcp6_prefix_only":            assignmentOptionalBool("When enabled, only an IPv6 prefix is requested, not an IPv6 address.", false),
			"dhcp6_request_dns":            assignmentOptionalBool("Whether to request DNS configuration from the DHCPv6 server. Only stored for `ipv6_type = \"dhcp6\"`.", true),
			"dhcp6_information_only":       assignmentOptionalBool("When enabled, no IPv6 address is requested, only configuration parameters like DNS.", false),
			"dhcp6_ia_pd_send_hint":        assignmentOptionalBool("When enabled, an IPv6 prefix hint is sent to indicate the desired prefix size for delegation.", false),
			"dhcp6_rapid_commit":           assignmentOptionalBool("When enabled, a rapid-commit option is sent in solicit messages and an immediate reply is awaited instead of advertisements.", false),
			"dhcp6_prefix_id":              assignmentOptionalString("Delegated hexadecimal IPv6 prefix ID (e.g. `0x0`). Determines the configurable /64 network ID based on the dynamic IPv6 connection.", "", assignmentHexIdValidator),
			"dhcp6_interface_id":           assignmentOptionalString("Hexadecimal IPv6 interface ID used for the lower part of the resulting IPv6 address (e.g. `0x1`).", "", assignmentHexIdValidator),
			"dhcp6_assoc_pd":               assignmentOptionalInt("Identity association ID (IAID) for the prefix request, if it has to be non-standard.", int64validator.AtLeast(-1)),
			"dhcp6_send_options":           assignmentOptionalString("DHCPv6 options to send to the server, one per line.", ""),
			"dhcp6_request_options":        assignmentOptionalString("DHCPv6 options to request from the server, one per line.", ""),
			"prefix_6rd":                   assignmentOptionalString("6RD IPv6 prefix assigned by your ISP, e.g. `2001:db8::/32`.", ""),
			"gateway_6rd":                  assignmentOptionalString("6RD IPv4 border relay address assigned by your ISP.", ""),
			"prefix_6rd_v4plen":            assignmentOptionalInt("6RD IPv4 prefix length. `0` embeds the entire IPv4 address in the 6RD prefix.", int64validator.Between(-1, 32)),
			"prefix_6rd_v4addr":            assignmentOptionalString("6RD IPv4 prefix address. Optionally overrides the automatic detection.", ""),
			"track6_interface_id":          assignmentOptionalString("Hexadecimal IPv6 interface ID used for the lower part of the resulting IPv6 address (e.g. `0x1`).", "", assignmentHexIdValidator),
			"track6_prefix_range":          assignmentOptionalInt("Length of the reserved prefix range for downstream prefix delegation, starting at the prefix ID. When unset, only the given prefix ID is reserved.", int64validator.Any(int64validator.OneOf(-1), int64validator.AtLeast(1))),
			"track6_assoc_pd":              assignmentOptionalInt("Identity association ID (IAID) for the prefix request, if it has to be non-standard.", int64validator.AtLeast(-1)),
			"dhcpd6_track6_allow_override": assignmentOptionalBool("When enabled, the DHCPv6 and Router Advertisements services for this interface can be configured manually.", false),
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
	str := func(desc string) dschema.StringAttribute {
		return dschema.StringAttribute{MarkdownDescription: desc, Computed: true}
	}
	bl := func(desc string) dschema.BoolAttribute {
		return dschema.BoolAttribute{MarkdownDescription: desc, Computed: true}
	}
	in := func(desc string) dschema.Int64Attribute {
		return dschema.Int64Attribute{MarkdownDescription: desc, Computed: true}
	}

	return dschema.Schema{
		MarkdownDescription: "Reads an interface assignment by identifier (e.g. `wan`, `lan`, `opt3`). Requires OPNsense 26.7.7 or later.",

		Attributes: map[string]dschema.Attribute{
			"id": dschema.StringAttribute{
				MarkdownDescription: "Technical identifier of the interface, used by hasync for example. E.g. `wan`, `lan`, `opt3`.",
				Required:            true,
			},
			"device":                           str("Device name to connect this interface to."),
			"description":                      str("You may enter a description here for your reference (not parsed). This is the interface name."),
			"enabled":                          bl("Enable this interface."),
			"lock":                             bl("Prevent interface removal."),
			"block_private":                    bl("When set, this option blocks traffic from IP addresses that are reserved for private networks as per RFC 1918 as well as loopback, link-local and Carrier-grade NAT addresses. This option should only be set for WAN interfaces that use the public IP address space."),
			"block_bogons":                     bl("When set, this option blocks traffic from IP addresses that are reserved (but not RFC 1918) or not yet assigned by IANA. Bogons are prefixes that should never appear in the Internet routing table, and obviously should not appear as the source address in any packets you receive."),
			"promiscuous":                      bl("Put interface into permanently promiscuous mode. Only to be used for specific usecases requiring the interface to receive all packets being received. When unsure, leave this disabled."),
			"gateway_interface":                bl("If the destination is directly reachable via an interface requiring no intermediary system to act as a gateway, you can select this option which allows dynamic gateways to be created without direct target addresses. Some tunnel types support this."),
			"spoof_mac":                        str("This field can be used to spoof the MAC address of the interface."),
			"mtu":                              in("If you leave this field blank, the adapter's default MTU will be used. This is typically 1500 bytes but can vary in some circumstances. `-1` when the default is used."),
			"mss":                              in("If you enter a value in this field, then MSS clamping for TCP connections to the value entered above minus 40 (IPv4) or 60 (IPv6) will be in effect (TCP/IP header size). `-1` when unset."),
			"ipv4_type":                        str("The primary type for this interface for IPv4 communication."),
			"ipv4_address":                     str("IPv4 address in CIDR notation."),
			"ipv4_gateway":                     str("Select a gateway from the list to reply the incoming packets to the proper next hop on their way back and apply source NAT when configured. This is typically disabled for LAN type interfaces."),
			"ipv6_type":                        str("The primary type for this interface for IPv6 communication."),
			"ipv6_address":                     str("IPv6 address in CIDR notation."),
			"ipv6_gateway":                     str("Select a gateway from the list to reply the incoming packets to the proper next hop on their way back. This is typically disabled for LAN type interfaces."),
			"dhcp_hostname":                    str("The value in this field is sent as the DHCP client identifier and hostname when requesting a DHCP lease. Some ISPs may require this (for client identification)."),
			"track6_interface":                 str("This selects the dynamic IPv6 WAN interface to track for configuration."),
			"track6_prefix_id":                 str("The value in this field is the delegated hexadecimal IPv6 prefix ID. This determines the configurable /64 network ID based on the dynamic IPv6 connection."),
			"media":                            str("Media type (speed and duplex) as `<media>\\t<mediaopt>`, as offered by OPNsense for this device. Leave unset for the default (typically autoselect)."),
			"hw_settings_overwrite":            bl("When enabled, the global hardware offloading settings are overwritten with the settings of this interface."),
			"disable_checksum_offloading":      bl("When enabled, hardware checksum offloading is disabled for this interface (requires `hw_settings_overwrite`)."),
			"disable_segmentation_offloading":  bl("When enabled, hardware TCP segmentation offloading (TSO) is disabled for this interface (requires `hw_settings_overwrite`)."),
			"disable_large_receive_offloading": bl("When enabled, hardware large receive offloading (LRO) is disabled for this interface (requires `hw_settings_overwrite`)."),
			"disable_vlan_hw_filter":           str("VLAN hardware filtering for this interface (requires `hw_settings_overwrite`): `0` enables it, `1` disables it, `2` leaves the driver default."),
			"dhcp_alias_address":               str("Fixed alias IPv4 address used by the DHCP client."),
			"dhcp_alias_subnet":                in("Fixed alias IPv4 subnet (prefix length) used by the DHCP client. `-1` when unset."),
			"dhcp_reject_from":                 dschema.SetAttribute{MarkdownDescription: "Set of upstream DHCP server IP addresses whose leases are ignored.", Computed: true, ElementType: types.StringType},
			"dhcp_honour_mtu":                  bl("When enabled, the MTU supplied by the ISP over DHCP is applied instead of ignored."),
			"dhcp_vlan_priority":               in("VLAN priority (PCP, `0`-`7`) to send DHCPv4 requests with. `-1` disables it. `-1` when unset."),
			"dhcp_send_options":                str("DHCPv4 options to send to the server, one per line."),
			"dhcp_request_options":             str("DHCPv4 options to request from the server, one per line."),
			"dhcp6_vlan_priority":              in("VLAN priority (PCP, `0`-`7`) to send DHCPv6 requests with. `-1` disables it. `-1` when unset."),
			"dhcp6_ia_pd_len":                  str("Delegated prefix length requested from the DHCPv6 server, as the OPNsense option value: `0` = /64, `1` = /63, ... `8` = /56, ... `16` = /48, or `none`. Only stored for `ipv6_type = \"dhcp6\"`."),
			"dhcp6_prefix_only":                bl("When enabled, only an IPv6 prefix is requested, not an IPv6 address."),
			"dhcp6_request_dns":                bl("Whether to request DNS configuration from the DHCPv6 server. Only stored for `ipv6_type = \"dhcp6\"`."),
			"dhcp6_information_only":           bl("When enabled, no IPv6 address is requested, only configuration parameters like DNS."),
			"dhcp6_ia_pd_send_hint":            bl("When enabled, an IPv6 prefix hint is sent to indicate the desired prefix size for delegation."),
			"dhcp6_rapid_commit":               bl("When enabled, a rapid-commit option is sent in solicit messages and an immediate reply is awaited instead of advertisements."),
			"dhcp6_prefix_id":                  str("Delegated hexadecimal IPv6 prefix ID (e.g. `0x0`). Determines the configurable /64 network ID based on the dynamic IPv6 connection."),
			"dhcp6_interface_id":               str("Hexadecimal IPv6 interface ID used for the lower part of the resulting IPv6 address (e.g. `0x1`)."),
			"dhcp6_assoc_pd":                   in("Identity association ID (IAID) for the prefix request, if it has to be non-standard. `-1` when unset."),
			"dhcp6_send_options":               str("DHCPv6 options to send to the server, one per line."),
			"dhcp6_request_options":            str("DHCPv6 options to request from the server, one per line."),
			"prefix_6rd":                       str("6RD IPv6 prefix assigned by your ISP, e.g. `2001:db8::/32`."),
			"gateway_6rd":                      str("6RD IPv4 border relay address assigned by your ISP."),
			"prefix_6rd_v4plen":                in("6RD IPv4 prefix length. `0` embeds the entire IPv4 address in the 6RD prefix. `-1` when unset."),
			"prefix_6rd_v4addr":                str("6RD IPv4 prefix address. Optionally overrides the automatic detection."),
			"track6_interface_id":              str("Hexadecimal IPv6 interface ID used for the lower part of the resulting IPv6 address (e.g. `0x1`)."),
			"track6_prefix_range":              in("Length of the reserved prefix range for downstream prefix delegation, starting at the prefix ID. When unset, only the given prefix ID is reserved. `-1` when unset."),
			"track6_assoc_pd":                  in("Identity association ID (IAID) for the prefix request, if it has to be non-standard. `-1` when unset."),
			"dhcpd6_track6_allow_override":     bl("When enabled, the DHCPv6 and Router Advertisements services for this interface can be configured manually."),
		},
	}
}

func convertAssignmentSchemaToStruct(d *assignmentResourceModel) (*interfaces.Assignment, error) {
	return &interfaces.Assignment{
		Description:                   d.Description.ValueString(),
		Device:                        api.SelectedMap(d.Device.ValueString()),
		Enable:                        tools.BoolToString(d.Enabled.ValueBool()),
		Lock:                          tools.BoolToString(d.Lock.ValueBool()),
		BlockPrivate:                  tools.BoolToString(d.BlockPrivate.ValueBool()),
		BlockBogons:                   tools.BoolToString(d.BlockBogons.ValueBool()),
		SpoofMac:                      d.SpoofMac.ValueString(),
		Promiscuous:                   tools.BoolToString(d.Promiscuous.ValueBool()),
		MTU:                           tools.Int64ToStringNegative(d.MTU.ValueInt64()),
		MSS:                           tools.Int64ToStringNegative(d.MSS.ValueInt64()),
		GatewayInterface:              tools.BoolToString(d.GatewayInterface.ValueBool()),
		IPv4Type:                      api.SelectedMap(d.IPv4Type.ValueString()),
		IPv4Address:                   d.IPv4Address.ValueString(),
		Gateway:                       api.SelectedMap(d.IPv4Gateway.ValueString()),
		IPv6Type:                      api.SelectedMap(d.IPv6Type.ValueString()),
		IPv6Address:                   d.IPv6Address.ValueString(),
		GatewayV6:                     api.SelectedMap(d.IPv6Gateway.ValueString()),
		DhcpHostname:                  d.DhcpHostname.ValueString(),
		Track6Interface:               api.SelectedMap(d.Track6Interface.ValueString()),
		Track6PrefixId:                d.Track6PrefixId.ValueString(),
		Media:                         api.SelectedMap(assignmentString(d.Media, "")),
		HwSettingsOverwrite:           assignmentBool(d.HwSettingsOverwrite, false),
		DisableChecksumOffloading:     assignmentBool(d.DisableChecksumOffloading, false),
		DisableSegmentationOffloading: assignmentBool(d.DisableSegmentationOffloading, false),
		DisableLargeReceiveOffloading: assignmentBool(d.DisableLargeReceiveOffloading, false),
		DisableVlanHwFilter:           api.SelectedMap(assignmentString(d.DisableVlanHwFilter, "0")),
		AliasAddress:                  assignmentString(d.DhcpAliasAddress, ""),
		AliasSubnet:                   assignmentInt(d.DhcpAliasSubnet),
		DhcpRejectFrom:                api.SelectedMapList(tools.SetToStringSlice(d.DhcpRejectFrom)),
		DhcpHonourMtu:                 assignmentBool(d.DhcpHonourMtu, false),
		DhcpVlanPrio:                  api.SelectedMap(assignmentInt(d.DhcpVlanPriority)),
		DhcpSendOptions:               assignmentString(d.DhcpSendOptions, ""),
		DhcpRequestOptions:            assignmentString(d.DhcpRequestOptions, ""),
		Dhcp6VlanPrio:                 api.SelectedMap(assignmentInt(d.Dhcp6VlanPriority)),
		Dhcp6IaPdLen:                  api.SelectedMap(assignmentString(d.Dhcp6IaPdLen, "0")),
		Dhcp6PrefixOnly:               assignmentBool(d.Dhcp6PrefixOnly, false),
		Dhcp6RequestDns:               assignmentBool(d.Dhcp6RequestDns, true),
		Dhcp6InformationOnly:          assignmentBool(d.Dhcp6InformationOnly, false),
		Dhcp6IaPdSendHint:             assignmentBool(d.Dhcp6IaPdSendHint, false),
		Dhcp6RapidCommit:              assignmentBool(d.Dhcp6RapidCommit, false),
		Dhcp6PrefixId:                 assignmentString(d.Dhcp6PrefixId, ""),
		Dhcp6Ifid:                     assignmentString(d.Dhcp6InterfaceId, ""),
		Dhcp6AssocPd:                  assignmentInt(d.Dhcp6AssocPd),
		Dhcp6SendOptions:              assignmentString(d.Dhcp6SendOptions, ""),
		Dhcp6RequestOptions:           assignmentString(d.Dhcp6RequestOptions, ""),
		Prefix6rd:                     assignmentString(d.Prefix6rd, ""),
		Gateway6rd:                    assignmentString(d.Gateway6rd, ""),
		Prefix6rdV4Plen:               assignmentInt(d.Prefix6rdV4Plen),
		Prefix6rdV4Addr:               assignmentString(d.Prefix6rdV4Addr, ""),
		Track6Ifid:                    assignmentString(d.Track6InterfaceId, ""),
		Track6PrefixRange:             assignmentInt(d.Track6PrefixRange),
		Track6AssocPd:                 assignmentInt(d.Track6AssocPd),
		Dhcpd6Track6AllowOverride:     assignmentBool(d.Dhcpd6Track6AllowOverride, false),
	}, nil
}

func convertAssignmentStructToSchema(d *interfaces.Assignment) (*assignmentResourceModel, error) {
	return &assignmentResourceModel{
		Device:                        types.StringValue(d.Device.String()),
		Description:                   tools.StringOrNull(d.Description),
		Enabled:                       types.BoolValue(tools.StringToBool(d.Enable)),
		Lock:                          types.BoolValue(tools.StringToBool(d.Lock)),
		BlockPrivate:                  types.BoolValue(tools.StringToBool(d.BlockPrivate)),
		BlockBogons:                   types.BoolValue(tools.StringToBool(d.BlockBogons)),
		SpoofMac:                      tools.StringOrNull(d.SpoofMac),
		Promiscuous:                   types.BoolValue(tools.StringToBool(d.Promiscuous)),
		MTU:                           types.Int64Value(tools.StringToInt64(d.MTU)),
		MSS:                           types.Int64Value(tools.StringToInt64(d.MSS)),
		GatewayInterface:              types.BoolValue(tools.StringToBool(d.GatewayInterface)),
		IPv4Type:                      tools.StringOrNull(d.IPv4Type.String()),
		IPv4Address:                   tools.StringOrNull(d.IPv4Address),
		IPv4Gateway:                   tools.StringOrNull(d.Gateway.String()),
		IPv6Type:                      tools.StringOrNull(d.IPv6Type.String()),
		IPv6Address:                   tools.StringOrNull(d.IPv6Address),
		IPv6Gateway:                   tools.StringOrNull(d.GatewayV6.String()),
		DhcpHostname:                  tools.StringOrNull(d.DhcpHostname),
		Track6Interface:               tools.StringOrNull(d.Track6Interface.String()),
		Track6PrefixId:                tools.StringOrNull(d.Track6PrefixId),
		Media:                         types.StringValue(d.Media.String()),
		HwSettingsOverwrite:           types.BoolValue(tools.StringToBool(d.HwSettingsOverwrite)),
		DisableChecksumOffloading:     types.BoolValue(tools.StringToBool(d.DisableChecksumOffloading)),
		DisableSegmentationOffloading: types.BoolValue(tools.StringToBool(d.DisableSegmentationOffloading)),
		DisableLargeReceiveOffloading: types.BoolValue(tools.StringToBool(d.DisableLargeReceiveOffloading)),
		DisableVlanHwFilter:           stringOrDefault(d.DisableVlanHwFilter.String(), "0"),
		DhcpAliasAddress:              types.StringValue(d.AliasAddress),
		DhcpAliasSubnet:               types.Int64Value(tools.StringToInt64(d.AliasSubnet)),
		DhcpRejectFrom:                tools.StringSliceToSet(d.DhcpRejectFrom),
		DhcpHonourMtu:                 types.BoolValue(tools.StringToBool(d.DhcpHonourMtu)),
		DhcpVlanPriority:              types.Int64Value(tools.StringToInt64(d.DhcpVlanPrio.String())),
		DhcpSendOptions:               types.StringValue(d.DhcpSendOptions),
		DhcpRequestOptions:            types.StringValue(d.DhcpRequestOptions),
		Dhcp6VlanPriority:             types.Int64Value(tools.StringToInt64(d.Dhcp6VlanPrio.String())),
		Dhcp6IaPdLen:                  stringOrDefault(d.Dhcp6IaPdLen.String(), "0"),
		Dhcp6PrefixOnly:               types.BoolValue(tools.StringToBool(d.Dhcp6PrefixOnly)),
		Dhcp6RequestDns:               types.BoolValue(tools.StringToBool(d.Dhcp6RequestDns)),
		Dhcp6InformationOnly:          types.BoolValue(tools.StringToBool(d.Dhcp6InformationOnly)),
		Dhcp6IaPdSendHint:             types.BoolValue(tools.StringToBool(d.Dhcp6IaPdSendHint)),
		Dhcp6RapidCommit:              types.BoolValue(tools.StringToBool(d.Dhcp6RapidCommit)),
		Dhcp6PrefixId:                 types.StringValue(d.Dhcp6PrefixId),
		Dhcp6InterfaceId:              types.StringValue(d.Dhcp6Ifid),
		Dhcp6AssocPd:                  types.Int64Value(tools.StringToInt64(d.Dhcp6AssocPd)),
		Dhcp6SendOptions:              types.StringValue(d.Dhcp6SendOptions),
		Dhcp6RequestOptions:           types.StringValue(d.Dhcp6RequestOptions),
		Prefix6rd:                     types.StringValue(d.Prefix6rd),
		Gateway6rd:                    types.StringValue(d.Gateway6rd),
		Prefix6rdV4Plen:               types.Int64Value(tools.StringToInt64(d.Prefix6rdV4Plen)),
		Prefix6rdV4Addr:               types.StringValue(d.Prefix6rdV4Addr),
		Track6InterfaceId:             types.StringValue(d.Track6Ifid),
		Track6PrefixRange:             types.Int64Value(tools.StringToInt64(d.Track6PrefixRange)),
		Track6AssocPd:                 types.Int64Value(tools.StringToInt64(d.Track6AssocPd)),
		Dhcpd6Track6AllowOverride:     types.BoolValue(tools.StringToBool(d.Dhcpd6Track6AllowOverride)),
	}, nil
}
