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
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ddnsKeyAlgorithms are the TSIG algorithms Kea accepts (KeaDhcpv4.xml).
var ddnsKeyAlgorithms = []string{"hmac-md5", "hmac-sha1", "hmac-sha224", "hmac-sha256", "hmac-sha384", "hmac-sha512"}

// ddnsConflictResolutionModes are the non-default conflict resolution modes;
// "" selects the Kea default (check-with-dhcid).
var ddnsConflictResolutionModes = []string{"no-check-with-dhcid", "check-exists-with-dhcid", "no-check-without-dhcid"}

// dhcpv4SubnetModel holds the attributes shared by the resource and the data
// source.
type dhcpv4SubnetModel struct {
	Subnet types.String `tfsdk:"subnet"`
	Pools  types.Set    `tfsdk:"pools"`

	ValidLifetime types.Int64 `tfsdk:"valid_lifetime"`

	MatchClientId types.Bool `tfsdk:"match_client_id"`

	AutoCollect types.Bool `tfsdk:"auto_collect"`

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

	Options types.Set `tfsdk:"options"`

	Interface     types.String `tfsdk:"interface"`
	MatchCode     types.Int64  `tfsdk:"match_code"`
	MatchEncoding types.String `tfsdk:"match_encoding"`
	MatchData     types.String `tfsdk:"match_data"`
	SubnetId      types.Int64  `tfsdk:"subnet_id"`

	ClasslessStaticRoutes types.Set    `tfsdk:"classless_static_routes"`
	V6OnlyPreferred       types.Int64  `tfsdk:"v6_only_preferred"`
	V4Dnr                 types.String `tfsdk:"v4_dnr"`

	Allocator types.String `tfsdk:"allocator"`
	PingCheck types.Bool   `tfsdk:"ping_check"`

	subnetDdnsModel

	Description types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

// dhcpv4SubnetResourceModel describes the resource data model.
type dhcpv4SubnetResourceModel struct {
	dhcpv4SubnetModel
	subnetDdnsSecretModel
}

// classlessStaticRouteModel is one option 121 route.
type classlessStaticRouteModel struct {
	DestinationNetwork types.String `tfsdk:"destination_network"`
	RouterIp           types.String `tfsdk:"router_ip"`
}

var keaClasslessStaticRouteTypes = map[string]attr.Type{
	"destination_network": types.StringType,
	"router_ip":           types.StringType,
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
			"domain_search": schema.SetAttribute{
				MarkdownDescription: "Set of Domain Names to be used by the client to locate not-fully-qualified domain names. Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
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
			"options": schema.SetAttribute{
				MarkdownDescription: "Set of custom option IDs (`opnsense_kea_dhcpv4_option`) to offer to the clients of this subnet. When unset, Terraform keeps the value configured in OPNsense; a new subnet gets `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,

				PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
			},
			"allocator": schema.StringAttribute{
				MarkdownDescription: "Allocator method to use when offering leases to clients: `iterative`, `random` or `flq` (free lease queue). Set to `\"\"` to use the Kea default. When unset, Terraform keeps the value configured in OPNsense; a new subnet gets `\"\"`.",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.String{stringvalidator.OneOf("", "iterative", "random", "flq")},
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"ping_check": schema.BoolAttribute{
				MarkdownDescription: "When enabled, the DHCP server pings an address to make sure it is not in use before allocating it to a host. When unset, Terraform keeps the value configured in OPNsense; a new subnet gets `false`.",
				Optional:            true,
				Computed:            true,

				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"interface": schema.StringAttribute{
				MarkdownDescription: "Interface identifier to bind this subnet to. Subnets on the same interface are grouped into a shared network. When unset, Terraform keeps the value configured in OPNsense; a new subnet gets `\"\"`.",
				Optional:            true,
				Computed:            true,

				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"match_code": schema.Int64Attribute{
				MarkdownDescription: "Only clients sending this DHCP option code with matching `match_data` may use this subnet. Set to `-1` to allow clients regardless of their options. When unset, Terraform keeps the value configured in OPNsense; a new subnet gets `-1`.",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.Int64{int64validator.Any(int64validator.OneOf(-1), int64validator.Between(1, 254))},
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"match_encoding": schema.StringAttribute{
				MarkdownDescription: "Encoding used to evaluate the match condition (same values as `opnsense_kea_dhcpv4_option.encoding`). When unset, Terraform keeps the value configured in OPNsense; a new subnet gets `\"\"`.",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.String{stringvalidator.OneOf(append([]string{""}, keaOptionEncodings...)...)},
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"match_data": schema.StringAttribute{
				MarkdownDescription: "Data to match against the option given by `match_code`. When unset, Terraform keeps the value configured in OPNsense; a new subnet gets `\"\"`.",
				Optional:            true,
				Computed:            true,

				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"subnet_id": schema.Int64Attribute{
				MarkdownDescription: "ID used to identify this subnet and its leases in the running configuration. Assigned by OPNsense when not set.",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.Int64{int64validator.Between(1, 4294967294)},
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"classless_static_routes": schema.SetNestedAttribute{
				MarkdownDescription: "Classless static routes (option 121) that the client should install in its routing cache. When unset, Terraform keeps the value configured in OPNsense; a new subnet gets `[]`.",
				Optional:            true,
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"destination_network": schema.StringAttribute{
							MarkdownDescription: "Destination network in CIDR notation, e.g. `10.10.0.0/16`.",
							Required:            true,
						},
						"router_ip": schema.StringAttribute{
							MarkdownDescription: "Gateway IP for the route.",
							Required:            true,
						},
					},
				},

				PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
			},
			"v6_only_preferred": schema.Int64Attribute{
				MarkdownDescription: "Number of seconds for which IPv6-only capable clients should disable DHCPv4 (option 108), at least 300. Set to `-1` to not send the option. When unset, Terraform keeps the value configured in OPNsense; a new subnet gets `-1`.",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.Int64{int64validator.Any(int64validator.OneOf(-1), int64validator.AtLeast(300))},
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"v4_dnr": schema.StringAttribute{
				MarkdownDescription: "DNR (Discovery of Network-designated Resolvers) option, see the Kea documentation for option `v4-dnr`. When unset, Terraform keeps the value configured in OPNsense; a new subnet gets `\"\"`.",
				Optional:            true,
				Computed:            true,

				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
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
	for k, v := range subnetDdnsResourceAttributes() {
		s.Attributes[k] = v
	}
	return s
}

func dhcpv4SubnetDataSourceSchema() dschema.Schema {
	s := dschema.Schema{
		MarkdownDescription: "Configure DHCPv4 subnets for Kea.",

		Attributes: map[string]dschema.Attribute{
			"id": dschema.StringAttribute{
				MarkdownDescription: "UUID of the resource.",
				Required:            true,
			},
			"subnet": dschema.StringAttribute{
				MarkdownDescription: "Subnet in use (e.g. `\"192.0.2.64/26\"`).",
				Computed:            true,
			},
			"pools": dschema.SetAttribute{
				MarkdownDescription: "Set of pools in range or subnet format.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"valid_lifetime": dschema.Int64Attribute{
				MarkdownDescription: "Valid lifetime for leases in this subnet, in seconds.",
				Computed:            true,
			},
			"match_client_id": dschema.BoolAttribute{
				MarkdownDescription: "Whether to match on client-identifier.",
				Computed:            true,
			},
			"auto_collect": dschema.BoolAttribute{
				MarkdownDescription: "Automatically update option data from the GUI for relevant attributes.",
				Computed:            true,
			},
			"routers": dschema.SetAttribute{
				MarkdownDescription: "Default gateways to offer to the clients.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"static_routes": dschema.SetNestedAttribute{
				MarkdownDescription: "Static routes that the client should install in its routing cache.",
				Computed:            true,
				NestedObject: dschema.NestedAttributeObject{
					Attributes: map[string]dschema.Attribute{
						"destination_ip": dschema.StringAttribute{
							MarkdownDescription: "Destination IP address for static route.",
							Computed:            true,
						},
						"router_ip": dschema.StringAttribute{
							MarkdownDescription: "Gateway IP for static route.",
							Computed:            true,
						},
					},
				},
			},
			"dns_servers": dschema.SetAttribute{
				MarkdownDescription: "DNS servers to offer to the clients.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"domain_name": dschema.StringAttribute{
				MarkdownDescription: "Domain name to offer to the client.",
				Computed:            true,
			},
			"domain_search": dschema.SetAttribute{
				MarkdownDescription: "Set of Domain Names to be used by the client to locate not-fully-qualified domain names.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"ntp_servers": dschema.SetAttribute{
				MarkdownDescription: "Set of IP addresses indicating NTP servers available to the client.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"time_servers": dschema.SetAttribute{
				MarkdownDescription: "Set of RFC 868 time servers available to the client.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"next_server": dschema.StringAttribute{
				MarkdownDescription: "Next server IP address.",
				Computed:            true,
			},
			"tftp_server": dschema.StringAttribute{
				MarkdownDescription: "TFTP server address or fqdn.",
				Computed:            true,
			},
			"tftp_bootfile": dschema.StringAttribute{
				MarkdownDescription: "Boot filename to request.",
				Computed:            true,
			},
			"options": dschema.SetAttribute{
				MarkdownDescription: "Set of custom option IDs offered to the clients of this subnet.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"allocator": dschema.StringAttribute{
				MarkdownDescription: "Allocator method used when offering leases to clients (`\"\"` for the Kea default).",
				Computed:            true,
			},
			"ping_check": dschema.BoolAttribute{
				MarkdownDescription: "Whether the DHCP server pings an address before allocating it.",
				Computed:            true,
			},
			"interface":         dschema.StringAttribute{MarkdownDescription: "Interface identifier the subnet is bound to.", Computed: true},
			"match_code":        dschema.Int64Attribute{MarkdownDescription: "DHCP option code clients must send to use this subnet (`-1` when unset).", Computed: true},
			"match_encoding":    dschema.StringAttribute{MarkdownDescription: "Encoding used to evaluate the match condition.", Computed: true},
			"match_data":        dschema.StringAttribute{MarkdownDescription: "Data matched against the option given by `match_code`.", Computed: true},
			"subnet_id":         dschema.Int64Attribute{MarkdownDescription: "ID used to identify this subnet and its leases.", Computed: true},
			"v6_only_preferred": dschema.Int64Attribute{MarkdownDescription: "Seconds for which IPv6-only capable clients disable DHCPv4 (`-1` when unset).", Computed: true},
			"v4_dnr":            dschema.StringAttribute{MarkdownDescription: "DNR (Discovery of Network-designated Resolvers) option.", Computed: true},
			"classless_static_routes": dschema.SetNestedAttribute{
				MarkdownDescription: "Classless static routes (option 121) offered to the clients.",
				Computed:            true,
				NestedObject: dschema.NestedAttributeObject{
					Attributes: map[string]dschema.Attribute{
						"destination_network": dschema.StringAttribute{MarkdownDescription: "Destination network.", Computed: true},
						"router_ip":           dschema.StringAttribute{MarkdownDescription: "Gateway IP for the route.", Computed: true},
					},
				},
			},
			"description": dschema.StringAttribute{
				MarkdownDescription: "Optional description here for your reference (not parsed).",
				Computed:            true,
			},
		},
	}
	for k, v := range subnetDdnsDataSourceAttributes() {
		s.Attributes[k] = v
	}
	return s
}

func convertDhcpv4SubnetSchemaToStruct(d *dhcpv4SubnetModel) (*kea.SubnetV4, error) {
	var routesList []staticRouteModel
	d.StaticRoutes.ElementsAs(context.Background(), &routesList, false)

	var routePieceList []string
	for _, route := range routesList {
		routePieceList = append(routePieceList, route.DestinationIp.ValueString()+","+
			route.RouterIp.ValueString())
	}

	options := []string{}
	if !d.Options.IsNull() && !d.Options.IsUnknown() {
		options = tools.SetToStringSlice(d.Options)
	}

	// Unset subnet_id lets OPNsense assign the next free ID.
	subnetId := ""
	if !d.SubnetId.IsNull() && !d.SubnetId.IsUnknown() {
		subnetId = tools.Int64ToString(d.SubnetId.ValueInt64())
	}

	var classlessList []classlessStaticRouteModel
	if !d.ClasslessStaticRoutes.IsNull() && !d.ClasslessStaticRoutes.IsUnknown() {
		d.ClasslessStaticRoutes.ElementsAs(context.Background(), &classlessList, false)
	}
	var classlessPieces []string
	for _, route := range classlessList {
		classlessPieces = append(classlessPieces, route.DestinationNetwork.ValueString()+" - "+route.RouterIp.ValueString())
	}

	ddns := d.subnetDdnsModel.toFields()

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
			DomainSearch:         tools.SetToStringSlice(d.DomainSearch),
			Routers:              tools.SetToStringSlice(d.Routers),
			StaticRoutes:         strings.Join(routePieceList, ";"),
			DomainName:           d.DomainName.ValueString(),
			NtpServers:           tools.SetToStringSlice(d.NTPServers),
			TimeServers:          tools.SetToStringSlice(d.TimeServers),
			TftpServerName:       d.TFTPServer.ValueString(),
			BootFileName:         d.TFTPBootfile.ValueString(),
			ClasslessStaticRoute: strings.Join(classlessPieces, ","),
			V6OnlyPreferred:      int64OrUnset(d.V6OnlyPreferred),
			V4Dnr:                d.V4Dnr.ValueString(),
		},
		Option:                     api.SelectedMapList(options),
		Allocator:                  api.SelectedMap(d.Allocator.ValueString()),
		PingCheck:                  tools.BoolToString(d.PingCheck.ValueBool()),
		DdnsForwardZone:            ddns.ForwardZone,
		DdnsReverseZone:            ddns.ReverseZone,
		DdnsQualifyingSuffix:       ddns.QualifyingSuffix,
		DdnsDnsServer:              ddns.DnsServer,
		DdnsDnsPort:                ddns.DnsPort,
		DdnsDomainKeyName:          ddns.KeyName,
		DdnsDomainKeyAlgorithm:     api.SelectedMap(ddns.KeyAlgorithm),
		DdnsOverrideNoUpdate:       ddns.OverrideNoUpdate,
		DdnsOverrideClientUpdate:   ddns.OverrideClientUpdate,
		DdnsUpdateOnRenew:          ddns.UpdateOnRenew,
		DdnsConflictResolutionMode: api.SelectedMap(ddns.ConflictResolutionMode),
		Interface:                  api.SelectedMap(d.Interface.ValueString()),
		MatchCode:                  api.SelectedMap(int64OrUnset(d.MatchCode)),
		MatchEncoding:              api.SelectedMap(d.MatchEncoding.ValueString()),
		MatchData:                  d.MatchData.ValueString(),
		SubnetId:                   subnetId,
		Description:                d.Description.ValueString(),
	}, nil
}

func convertDhcpv4SubnetStructToSchema(d *kea.SubnetV4) (*dhcpv4SubnetModel, error) {
	model := &dhcpv4SubnetModel{
		Subnet:            types.StringValue(d.Subnet),
		Pools:             tools.StringSliceToSet(strings.Split(d.Pools, "\n")),
		ValidLifetime:     tools.StringToInt64Null(d.ValidLifetime),
		MatchClientId:     types.BoolValue(tools.StringToBool(d.MatchClientId)),
		AutoCollect:       types.BoolValue(tools.StringToBool(d.OptionDataAutoCollect)),
		Routers:           tools.StringSliceToSet(d.OptionData.Routers),
		DomainNameServers: tools.StringSliceToSet(d.OptionData.DomainNameServers),
		DomainName:        types.StringValue(d.OptionData.DomainName),
		DomainSearch:      tools.StringSliceToSet(d.OptionData.DomainSearch),
		NTPServers:        tools.StringSliceToSet(d.OptionData.NtpServers),
		TimeServers:       tools.StringSliceToSet(d.OptionData.TimeServers),
		NextServer:        types.StringValue(d.NextServer),
		TFTPServer:        types.StringValue(d.OptionData.TftpServerName),
		TFTPBootfile:      types.StringValue(d.OptionData.BootFileName),
		Description:       types.StringValue(d.Description),
		Options:           tools.StringSliceToSet(d.Option),
		Allocator:         types.StringValue(d.Allocator.String()),
		PingCheck:         types.BoolValue(tools.StringToBool(d.PingCheck)),

		subnetDdnsModel: subnetDdnsFields{
			ForwardZone:            d.DdnsForwardZone,
			ReverseZone:            d.DdnsReverseZone,
			QualifyingSuffix:       d.DdnsQualifyingSuffix,
			DnsServer:              d.DdnsDnsServer,
			DnsPort:                d.DdnsDnsPort,
			KeyName:                d.DdnsDomainKeyName,
			KeyAlgorithm:           string(d.DdnsDomainKeyAlgorithm),
			OverrideNoUpdate:       d.DdnsOverrideNoUpdate,
			OverrideClientUpdate:   d.DdnsOverrideClientUpdate,
			UpdateOnRenew:          d.DdnsUpdateOnRenew,
			ConflictResolutionMode: string(d.DdnsConflictResolutionMode),
		}.toModel(),

		Interface:       types.StringValue(d.Interface.String()),
		MatchCode:       types.Int64Value(tools.StringToInt64(d.MatchCode.String())),
		MatchEncoding:   types.StringValue(d.MatchEncoding.String()),
		MatchData:       types.StringValue(d.MatchData),
		SubnetId:        tools.StringToInt64Null(d.SubnetId),
		V6OnlyPreferred: types.Int64Value(tools.StringToInt64(d.OptionData.V6OnlyPreferred)),
		V4Dnr:           types.StringValue(d.OptionData.V4Dnr),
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

	classless := []classlessStaticRouteModel{}
	for _, item := range strings.Split(d.OptionData.ClasslessStaticRoute, ",") {
		parts := strings.SplitN(item, "-", 2)
		if len(parts) != 2 {
			continue
		}
		classless = append(classless, classlessStaticRouteModel{
			DestinationNetwork: types.StringValue(strings.TrimSpace(parts[0])),
			RouterIp:           types.StringValue(strings.TrimSpace(parts[1])),
		})
	}
	model.ClasslessStaticRoutes, _ = types.SetValueFrom(context.Background(),
		types.ObjectType{AttrTypes: keaClasslessStaticRouteTypes}, classless)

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

// dhcpv4SubnetAttributesV0 are the attributes of schema version 0.
var dhcpv4SubnetAttributesV0 = []string{
	"subnet", "pools", "match_client_id", "auto_collect", "routers", "static_routes", "dns_servers",
	"domain_name", "domain_search", "ntp_servers", "time_servers", "next_server", "tftp_server",
	"tftp_bootfile", "description", "id",
}

func dhcpv4SubnetResourceSchemaV0() schema.Schema {
	current := dhcpv4SubnetResourceSchema()
	previous := schema.Schema{Version: 0, Attributes: map[string]schema.Attribute{}}
	for _, name := range dhcpv4SubnetAttributesV0 {
		previous.Attributes[name] = current.Attributes[name]
	}
	return previous
}
