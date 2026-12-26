package kea

import (
	"context"
	"strings"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// dhcpv4SubnetResourceModel describes the resource data model.
type dhcpv4SubnetResourceModel struct {
	Subnet types.String `tfsdk:"subnet"`
	Pools  types.Set    `tfsdk:"pools"`

	ValidLifetime types.Int64 `tfsdk:"valid_lifetime"`

	MatchClientId types.Bool `tfsdk:"match_client_id"`

	AutoCollect types.Bool `tfsdk:"auto_collect"`

	Routers      types.Set `tfsdk:"routers"`
	StaticRoutes types.Set `tfsdk:"static_routes"`

	DomainNameServers types.Set    `tfsdk:"dns_servers"`
	DomainName        types.String `tfsdk:"domain_name"`
	DomainSearch      types.List   `tfsdk:"domain_search"`

	NTPServers  types.Set `tfsdk:"ntp_servers"`
	TimeServers types.Set `tfsdk:"time_servers"`

	NextServer   types.String `tfsdk:"next_server"`
	TFTPServer   types.String `tfsdk:"tftp_server"`
	TFTPBootfile types.String `tfsdk:"tftp_bootfile"`

	Options               types.Set    `tfsdk:"options"`
	Allocator             types.String `tfsdk:"allocator"`
	PingCheck             types.Bool   `tfsdk:"ping_check"`
	Interface             types.String `tfsdk:"interface"`
	MatchCode             types.Int64  `tfsdk:"match_code"`
	MatchEncoding         types.String `tfsdk:"match_encoding"`
	MatchData             types.String `tfsdk:"match_data"`
	SubnetId              types.Int64  `tfsdk:"subnet_id"`
	ClasslessStaticRoutes types.Set    `tfsdk:"classless_static_routes"`
	V6OnlyPreferred       types.Int64  `tfsdk:"v6_only_preferred"`
	V4Dnr                 types.String `tfsdk:"v4_dnr"`

	subnetDdnsModel

	Description types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func dhcpv4SubnetResourceSchema() schema.Schema {
	s := schema.Schema{
		MarkdownDescription: "Configure DHCPv4 subnets for Kea.",
		Version:             1,

		Attributes: map[string]schema.Attribute{
			"subnet": schema.StringAttribute{
				MarkdownDescription: "Subnet to use (e.g. `\"192.0.2.64/26\"`), should be large enough to hold the specified pools and reservations.",
				Required:            true,
			},
			"pools": schema.SetAttribute{
				MarkdownDescription: "Set of pools in range or subnet format (e.g. `\"192.168.0.100 - 192.168.0.200\"` , `\"192.0.2.64/26\"`). Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"valid_lifetime": schema.Int64Attribute{
				MarkdownDescription: "Valid lifetime for leases in this subnet, in seconds. When omitted, the global Kea DHCPv4 valid lifetime is inherited.",
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
				},
			},
			"match_client_id": schema.BoolAttribute{
				MarkdownDescription: "By default, KEA uses client-identifiers instead of MAC addresses to locate clients, disabling this option changes back to matching on MAC address which is used by most dhcp implementations. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"auto_collect": schema.BoolAttribute{
				MarkdownDescription: "Automatically update option data from the GUI for relevant attributes. When set, values for `routers`, `dns_servers` and `ntp_servers` will be ignored. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"routers": schema.SetAttribute{
				MarkdownDescription: "Default gateways to offer to the clients. Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"static_routes": schema.SetNestedAttribute{
				MarkdownDescription: "Static routes that the client should install in its routing cache. Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"destination_ip": schema.StringAttribute{
							MarkdownDescription: "Destination IP address for static route.",
							Required:            true,
						},
						"router_ip": schema.StringAttribute{
							MarkdownDescription: "Gateway IP for static route.",
							Required:            true,
						},
					},
				},
				Default: setdefault.StaticValue(
					tools.EmptySetValue(
						types.ObjectType{
							AttrTypes: keaStaticRouteTypes,
						},
					),
				),
			},
			"dns_servers": schema.SetAttribute{
				MarkdownDescription: "DNS servers to offer to the clients. Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"domain_name": schema.StringAttribute{
				MarkdownDescription: "Domain name to offer to the client, set to this firewall's domain name when left empty. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"domain_search": schema.ListAttribute{
				MarkdownDescription: "Specifies a search list of Domain Names to be used by the client to locate not-fully-qualified domain names. Clients try them in the given order. Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             listdefault.StaticValue(tools.EmptyListValue(types.StringType)),
			},
			"ntp_servers": schema.SetAttribute{
				MarkdownDescription: "Set of IP addresses indicating NTP (RFC 5905) servers available to the client. Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"time_servers": schema.SetAttribute{
				MarkdownDescription: "Set of RFC 868 time servers available to the client. Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"next_server": schema.StringAttribute{
				MarkdownDescription: "Next server IP address. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"tftp_server": schema.StringAttribute{
				MarkdownDescription: "TFTP server address or fqdn. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"tftp_bootfile": schema.StringAttribute{
				MarkdownDescription: "Boot filename to request. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"options": keaComputedSet("Select custom DHCPv4 options (`opnsense_kea_dhcpv4_option` IDs) to offer to the clients."),
			"allocator": keaComputedString("Select allocator method to use when offering leases to clients: `iterative`, `random`, `flq`, or `\"\"` for the Kea default.",
				stringvalidator.OneOf("", "iterative", "random", "flq")),
			"ping_check": keaComputedBool("When enabled, the DHCP server will use a ping to ensure that an address is not in use before allocating it to a host. OPNsense 26.7.5 and later."),
			"interface": keaComputedString("Bind this subnet to an interface (e.g. `lan`, or `\"\"` for none). Subnets selecting the same interface are grouped into a shared network. " +
				"This is useful if multiple different subnets should be served from the same interface. OPNsense 26.7.9 and later."),
			"match_code": keaComputedInt64("Only clients sending this DHCP option code with matching `match_data` may use this subnet. `-1` allows clients regardless of their DHCP options. OPNsense 26.7.9 and later.",
				int64validator.Any(int64validator.OneOf(-1), int64validator.Between(1, 254))),
			"match_encoding": keaComputedString("Encoding used to evaluate the match condition, same values as `opnsense_kea_dhcpv4_option.encoding`, or `\"\"`. OPNsense 26.7.9 and later.",
				stringvalidator.OneOf(append([]string{""}, keaOptionEncodings...)...)),
			"match_data": keaComputedString("Data to match against the DHCP option given by `match_code`. OPNsense 26.7.9 and later."),
			"subnet_id": keaComputedInt64("ID used to identify this subnet and its leases in the running configuration. OPNsense assigns the next free ID when it is not set. `-1` on OPNsense versions before 26.7.2, which have no subnet IDs.",
				int64validator.Any(int64validator.OneOf(-1), int64validator.Between(1, 4294967294))),
			"classless_static_routes": keaClasslessStaticRoutesAttribute(),
			"v6_only_preferred": keaComputedInt64("IPv6-only Preferred (option 108): the number of seconds for which the client should disable DHCPv4. The minimum value is 300 seconds. `-1` does not send the option.",
				int64validator.Any(int64validator.OneOf(-1), int64validator.AtLeast(300))),
			"v4_dnr": keaComputedString("DNR (Discovery of Network-designated Resolvers) option content, only single backslashes required. See the Kea documentation for option `v4-dnr` to understand the syntax."),
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description here for your reference (not parsed).",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the subnet.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
	subnetDdnsAttributes(s.Attributes, "200.10.10.in-addr.arpa.")
	return s
}

func convertDhcpv4SubnetSchemaToStruct(d *dhcpv4SubnetResourceModel) (*kea.SubnetV4, error) {
	var routesList []staticRouteModel
	d.StaticRoutes.ElementsAs(context.Background(), &routesList, false)

	var routePieceList []string
	for _, route := range routesList {
		routePieceList = append(routePieceList, route.DestinationIp.ValueString()+","+
			route.RouterIp.ValueString())
	}

	validLifetime := ""
	if !d.ValidLifetime.IsNull() && !d.ValidLifetime.IsUnknown() {
		validLifetime = tools.Int64ToString(d.ValidLifetime.ValueInt64())
	}

	return &kea.SubnetV4{
		Subnet:                d.Subnet.ValueString(),
		ValidLifetime:         validLifetime,
		NextServer:            d.NextServer.ValueString(),
		Pools:                 tools.SetToString(d.Pools, "\n"),
		MatchClientId:         tools.BoolToString(d.MatchClientId.ValueBool()),
		OptionDataAutoCollect: tools.BoolToString(d.AutoCollect.ValueBool()),
		OptionData: kea.OptionDataV4{
			DomainNameServers:    tools.SetToStringSlice(d.DomainNameServers),
			DomainSearch:         tools.ListToStringSlice(d.DomainSearch),
			Routers:              tools.SetToStringSlice(d.Routers),
			StaticRoutes:         strings.Join(routePieceList, ";"),
			DomainName:           d.DomainName.ValueString(),
			NtpServers:           tools.SetToStringSlice(d.NTPServers),
			TimeServers:          tools.SetToStringSlice(d.TimeServers),
			TftpServerName:       d.TFTPServer.ValueString(),
			BootFileName:         d.TFTPBootfile.ValueString(),
			ClasslessStaticRoute: classlessStaticRoutesPtr(d.ClasslessStaticRoutes),
			V6OnlyPreferred:      int64Ptr(d.V6OnlyPreferred),
			V4Dnr:                d.V4Dnr.ValueStringPointer(),
		},
		Option:        setPtr(d.Options),
		Allocator:     selectedMapPtr(d.Allocator),
		PingCheck:     tools.BoolToString(d.PingCheck.ValueBool()),
		Interface:     selectedMapPtr(d.Interface),
		MatchCode:     (*api.SelectedMap)(int64Ptr(d.MatchCode)),
		MatchEncoding: selectedMapPtr(d.MatchEncoding),
		MatchData:     d.MatchData.ValueStringPointer(),
		SubnetId:      int64OrUnset(d.SubnetId),
		Description:   d.Description.ValueString(),

		DdnsForwardZone:            d.DdnsForwardZone.ValueStringPointer(),
		DdnsReverseZone:            d.DdnsReverseZone.ValueStringPointer(),
		DdnsQualifyingSuffix:       d.DdnsQualifyingSuffix.ValueStringPointer(),
		DdnsDnsServer:              d.DdnsDnsServer.ValueStringPointer(),
		DdnsDnsPort:                int64Ptr(d.DdnsDnsPort),
		DdnsDomainKeyName:          d.DdnsDomainKeyName.ValueStringPointer(),
		DdnsDomainKeySecret:        d.DdnsDomainKeySecret.ValueStringPointer(),
		DdnsDomainKeyAlgorithm:     selectedMapPtr(d.DdnsDomainKeyAlgorithm),
		DdnsOverrideNoUpdate:       boolPtr(d.DdnsOverrideNoUpdate),
		DdnsOverrideClientUpdate:   boolPtr(d.DdnsOverrideClientUpdate),
		DdnsUpdateOnRenew:          boolPtr(d.DdnsUpdateOnRenew),
		DdnsConflictResolutionMode: selectedMapPtr(d.DdnsConflictResolutionMode),
	}, nil
}

func convertDhcpv4SubnetStructToSchema(d *kea.SubnetV4) (*dhcpv4SubnetResourceModel, error) {
	model := &dhcpv4SubnetResourceModel{
		Subnet:            types.StringValue(d.Subnet),
		Pools:             tools.StringSliceToSet(strings.Split(d.Pools, "\n")),
		ValidLifetime:     tools.StringToInt64Null(d.ValidLifetime),
		MatchClientId:     types.BoolValue(tools.StringToBool(d.MatchClientId)),
		AutoCollect:       types.BoolValue(tools.StringToBool(d.OptionDataAutoCollect)),
		Routers:           tools.StringSliceToSet(d.OptionData.Routers),
		DomainNameServers: tools.StringSliceToSet(d.OptionData.DomainNameServers),
		DomainName:        types.StringValue(d.OptionData.DomainName),
		DomainSearch:      tools.StringSliceToList(d.OptionData.DomainSearch),
		NTPServers:        tools.StringSliceToSet(d.OptionData.NtpServers),
		TimeServers:       tools.StringSliceToSet(d.OptionData.TimeServers),
		NextServer:        types.StringValue(d.NextServer),
		TFTPServer:        types.StringValue(d.OptionData.TftpServerName),
		TFTPBootfile:      types.StringValue(d.OptionData.BootFileName),
		Description:       types.StringValue(d.Description),

		Options:               tools.StringSliceToSet(deref(d.Option)),
		Allocator:             types.StringValue(string(deref(d.Allocator))),
		PingCheck:             types.BoolValue(tools.StringToBool(d.PingCheck)),
		Interface:             types.StringValue(string(deref(d.Interface))),
		MatchCode:             types.Int64Value(tools.StringToInt64(string(deref(d.MatchCode)))),
		MatchEncoding:         types.StringValue(string(deref(d.MatchEncoding))),
		MatchData:             types.StringValue(deref(d.MatchData)),
		SubnetId:              types.Int64Value(tools.StringToInt64(d.SubnetId)),
		ClasslessStaticRoutes: classlessStaticRoutesFromString(deref(d.OptionData.ClasslessStaticRoute)),
		V6OnlyPreferred:       types.Int64Value(tools.StringToInt64(deref(d.OptionData.V6OnlyPreferred))),
		V4Dnr:                 types.StringValue(deref(d.OptionData.V4Dnr)),

		subnetDdnsModel: subnetDdnsModel{
			DdnsForwardZone:            types.StringValue(deref(d.DdnsForwardZone)),
			DdnsReverseZone:            types.StringValue(deref(d.DdnsReverseZone)),
			DdnsQualifyingSuffix:       types.StringValue(deref(d.DdnsQualifyingSuffix)),
			DdnsDnsServer:              types.StringValue(deref(d.DdnsDnsServer)),
			DdnsDnsPort:                types.Int64Value(tools.StringToInt64(deref(d.DdnsDnsPort))),
			DdnsDomainKeyName:          types.StringValue(deref(d.DdnsDomainKeyName)),
			DdnsDomainKeySecret:        types.StringValue(deref(d.DdnsDomainKeySecret)),
			DdnsDomainKeyAlgorithm:     types.StringValue(string(deref(d.DdnsDomainKeyAlgorithm))),
			DdnsOverrideNoUpdate:       types.BoolValue(tools.StringToBool(deref(d.DdnsOverrideNoUpdate))),
			DdnsOverrideClientUpdate:   types.BoolValue(tools.StringToBool(deref(d.DdnsOverrideClientUpdate))),
			DdnsUpdateOnRenew:          types.BoolValue(tools.StringToBool(deref(d.DdnsUpdateOnRenew))),
			DdnsConflictResolutionMode: types.StringValue(string(deref(d.DdnsConflictResolutionMode))),
		},
	}

	v, _ := types.SetValue(
		types.ObjectType{
			AttrTypes: keaStaticRouteTypes,
		},
		[]attr.Value{},
	)

	routeSlice := strings.Split(d.OptionData.StaticRoutes, ";")
	routes := []staticRouteModel{}

	if len(routeSlice) > 0 {
		for _, i := range routeSlice {
			routePiece := strings.Split(i, ",")
			if len(routePiece) != 2 {
				continue
			}
			routes = append(routes, staticRouteModel{
				DestinationIp: types.StringValue(routePiece[0]),
				RouterIp:      types.StringValue(routePiece[1]),
			})
		}

		v, _ = types.SetValueFrom(
			context.Background(),
			types.ObjectType{
				AttrTypes: keaStaticRouteTypes,
			},
			routes,
		)
	}
	model.StaticRoutes = v

	return model, nil
}

// dhcpv4SubnetResourceModelV0 describes the resource state before valid_lifetime was added.
type dhcpv4SubnetResourceModelV0 struct {
	Subnet types.String `tfsdk:"subnet"`
	Pools  types.Set    `tfsdk:"pools"`

	MatchClientId types.Bool `tfsdk:"match_client_id"`
	AutoCollect   types.Bool `tfsdk:"auto_collect"`

	Routers      types.Set `tfsdk:"routers"`
	StaticRoutes types.Set `tfsdk:"static_routes"`

	DomainNameServers types.Set    `tfsdk:"dns_servers"`
	DomainName        types.String `tfsdk:"domain_name"`
	DomainSearch      types.Set    `tfsdk:"domain_search"`

	NTPServers  types.Set `tfsdk:"ntp_servers"`
	TimeServers types.Set `tfsdk:"time_servers"`

	NextServer   types.String `tfsdk:"next_server"`
	TFTPServer   types.String `tfsdk:"tftp_server"`
	TFTPBootfile types.String `tfsdk:"tftp_bootfile"`

	Description types.String `tfsdk:"description"`
	Id          types.String `tfsdk:"id"`
}

func dhcpv4SubnetResourceSchemaV0() schema.Schema {
	previous := dhcpv4SubnetResourceSchema()
	previous.Version = 0
	// Attributes added after schema version 0; their state starts out null.
	for _, a := range []string{"valid_lifetime", "options", "allocator", "ping_check", "interface", "match_code", "match_encoding",
		"match_data", "subnet_id", "classless_static_routes", "v6_only_preferred", "v4_dnr"} {
		delete(previous.Attributes, a)
	}
	for _, a := range subnetDdnsAttributeNames {
		delete(previous.Attributes, a)
	}
	return previous
}
