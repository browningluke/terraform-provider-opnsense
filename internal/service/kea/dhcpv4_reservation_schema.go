package kea

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// dhcpv4ReservationResourceModel describes the resource data model.
type dhcpv4ReservationResourceModel struct {
	SubnetId types.String `tfsdk:"subnet_id"`

	IpAddress  types.String `tfsdk:"ip_address"`
	MacAddress types.String `tfsdk:"mac_address"`
	Hostname   types.String `tfsdk:"hostname"`

	ClientId              types.String `tfsdk:"client_id"`
	NextServer            types.String `tfsdk:"next_server"`
	Options               types.Set    `tfsdk:"options"`
	Routers               types.Set    `tfsdk:"routers"`
	StaticRoutes          types.Set    `tfsdk:"static_routes"`
	ClasslessStaticRoutes types.Set    `tfsdk:"classless_static_routes"`
	DomainNameServers     types.Set    `tfsdk:"dns_servers"`
	DomainName            types.String `tfsdk:"domain_name"`
	DomainSearch          types.List   `tfsdk:"domain_search"`
	NTPServers            types.Set    `tfsdk:"ntp_servers"`
	TimeServers           types.Set    `tfsdk:"time_servers"`
	TFTPServer            types.String `tfsdk:"tftp_server"`
	TFTPBootfile          types.String `tfsdk:"tftp_bootfile"`

	Description types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func dhcpv4ReservationResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Configure DHCPv4 reservations for Kea.",

		Attributes: map[string]schema.Attribute{
			"subnet_id": schema.StringAttribute{
				MarkdownDescription: "Subnet ID the reservation belongs to.",
				Required:            true,
			},
			"ip_address": schema.StringAttribute{
				MarkdownDescription: "IP address to offer to the client.",
				Required:            true,
			},
			"mac_address": schema.StringAttribute{
				MarkdownDescription: "MAC/Ether address of the client in question. Set either this or `client_id`, not both. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"hostname": schema.StringAttribute{
				MarkdownDescription: "Hostname to offer to the client. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"client_id":               keaComputedString("ID of the client in question, e.g. `\"01:aa:bb:cc:dd:ee:ff\"`. Set either this or `mac_address`, not both."),
			"next_server":             keaComputedString("Boot server IPv4 address sent in the BOOTP siaddr field."),
			"options":                 keaComputedSet("Select custom DHCPv4 options (`opnsense_kea_dhcpv4_option` IDs) to offer to the client."),
			"routers":                 keaComputedSet("Default gateways to offer to the clients."),
			"static_routes":           keaStaticRoutesAttribute(),
			"classless_static_routes": keaClasslessStaticRoutesAttribute(),
			"dns_servers":             keaComputedSet("DNS servers to offer to the clients."),
			"domain_name":             keaComputedString("A custom domain name to offer to the client."),
			"domain_search":           keaComputedList("Specifies a search list of Domain Names to be used by the client to locate not-fully-qualified domain names. Clients try them in the given order."),
			"ntp_servers":             keaComputedSet("Specifies a list of IP addresses indicating NTP (RFC 5905) servers available to the client."),
			"time_servers":            keaComputedSet("Specifies a list of RFC 868 time servers available to the client."),
			"tftp_server":             keaComputedString("TFTP server address or fqdn."),
			"tftp_bootfile":           keaComputedString("Boot filename to request."),
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description here for your reference (not parsed).",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the reservation.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func convertDhcpv4ReservationSchemaToStruct(d *dhcpv4ReservationResourceModel) (*kea.ReservationV4, error) {
	return &kea.ReservationV4{
		Subnet:     api.SelectedMap(d.SubnetId.ValueString()),
		IpAddress:  d.IpAddress.ValueString(),
		HwAddress:  d.MacAddress.ValueString(),
		Hostname:   d.Hostname.ValueString(),
		ClientId:   d.ClientId.ValueStringPointer(),
		NextServer: d.NextServer.ValueStringPointer(),
		Option:     setPtr(d.Options),
		// Sent whole: the provider models every option data field.
		OptionData: &kea.OptionDataV4{
			Routers:              tools.SetToStringSlice(d.Routers),
			StaticRoutes:         staticRoutesToString(d.StaticRoutes),
			ClasslessStaticRoute: classlessStaticRoutesPtr(d.ClasslessStaticRoutes),
			DomainNameServers:    tools.SetToStringSlice(d.DomainNameServers),
			DomainName:           d.DomainName.ValueString(),
			DomainSearch:         tools.ListToStringSlice(d.DomainSearch),
			NtpServers:           tools.SetToStringSlice(d.NTPServers),
			TimeServers:          tools.SetToStringSlice(d.TimeServers),
			TftpServerName:       d.TFTPServer.ValueString(),
			BootFileName:         d.TFTPBootfile.ValueString(),
		},
		Description: d.Description.ValueString(),
	}, nil
}

func convertDhcpv4ReservationStructToSchema(d *kea.ReservationV4) (*dhcpv4ReservationResourceModel, error) {
	od := deref(d.OptionData)
	return &dhcpv4ReservationResourceModel{
		SubnetId:    types.StringValue(d.Subnet.String()),
		IpAddress:   types.StringValue(d.IpAddress),
		MacAddress:  types.StringValue(d.HwAddress),
		Hostname:    types.StringValue(d.Hostname),
		Description: types.StringValue(d.Description),

		ClientId:              types.StringValue(deref(d.ClientId)),
		NextServer:            types.StringValue(deref(d.NextServer)),
		Options:               tools.StringSliceToSet(deref(d.Option)),
		Routers:               tools.StringSliceToSet(od.Routers),
		StaticRoutes:          staticRoutesFromString(od.StaticRoutes),
		ClasslessStaticRoutes: classlessStaticRoutesFromString(deref(od.ClasslessStaticRoute)),
		DomainNameServers:     tools.StringSliceToSet(od.DomainNameServers),
		DomainName:            types.StringValue(od.DomainName),
		DomainSearch:          tools.StringSliceToList(od.DomainSearch),
		NTPServers:            tools.StringSliceToSet(od.NtpServers),
		TimeServers:           tools.StringSliceToSet(od.TimeServers),
		TFTPServer:            types.StringValue(od.TftpServerName),
		TFTPBootfile:          types.StringValue(od.BootFileName),
	}, nil
}
