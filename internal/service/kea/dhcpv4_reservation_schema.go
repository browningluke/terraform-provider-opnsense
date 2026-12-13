package kea

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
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

	Options types.Set `tfsdk:"options"`

	ClientId   types.String `tfsdk:"client_id"`
	NextServer types.String `tfsdk:"next_server"`

	Routers               types.Set    `tfsdk:"routers"`
	StaticRoutes          types.Set    `tfsdk:"static_routes"`
	ClasslessStaticRoutes types.Set    `tfsdk:"classless_static_routes"`
	DomainNameServers     types.Set    `tfsdk:"dns_servers"`
	DomainName            types.String `tfsdk:"domain_name"`
	DomainSearch          types.Set    `tfsdk:"domain_search"`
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
				MarkdownDescription: "MAC/Ether address of the client in question.",
				Required:            true,
			},
			"hostname": schema.StringAttribute{
				MarkdownDescription: "Hostname to offer to the client. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"options": schema.SetAttribute{
				MarkdownDescription: "Set of custom option IDs (`opnsense_kea_dhcpv4_option`) to offer to this client. When unset, Terraform keeps the value configured in OPNsense; a new reservation gets `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,

				PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
			},
			"client_id": schema.StringAttribute{
				MarkdownDescription: "Client identifier of the client, as colon-separated hex bytes (e.g. `\"01:aa:bb:cc:dd:ee:ff\"`). When unset, Terraform keeps the value configured in OPNsense; a new reservation gets `\"\"`.",
				Optional:            true,
				Computed:            true,

				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"next_server": schema.StringAttribute{
				MarkdownDescription: "Next server IP address (for network boot). When unset, Terraform keeps the value configured in OPNsense; a new reservation gets `\"\"`.",
				Optional:            true,
				Computed:            true,

				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"routers":     reservationStringSet("Default gateways to offer to the client."),
			"dns_servers": reservationStringSet("DNS servers to offer to the client."),
			"domain_name": schema.StringAttribute{
				MarkdownDescription: "Domain name to offer to the client. When unset, Terraform keeps the value configured in OPNsense; a new reservation gets `\"\"`.",
				Optional:            true,
				Computed:            true,

				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"domain_search": reservationStringSet("Search list of domain names the client uses to resolve unqualified names."),
			"ntp_servers":   reservationStringSet("NTP servers to offer to the client."),
			"time_servers":  reservationStringSet("RFC 868 time servers to offer to the client."),
			"tftp_server": schema.StringAttribute{
				MarkdownDescription: "TFTP server address or FQDN. When unset, Terraform keeps the value configured in OPNsense; a new reservation gets `\"\"`.",
				Optional:            true,
				Computed:            true,

				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"tftp_bootfile": schema.StringAttribute{
				MarkdownDescription: "Boot filename to request. When unset, Terraform keeps the value configured in OPNsense; a new reservation gets `\"\"`.",
				Optional:            true,
				Computed:            true,

				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"static_routes": schema.SetNestedAttribute{
				MarkdownDescription: "Static routes that the client should install in its routing cache. When unset, Terraform keeps the value configured in OPNsense; a new reservation gets `[]`.",
				Optional:            true,
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"destination_ip": schema.StringAttribute{MarkdownDescription: "Destination IP address for the route.", Required: true},
						"router_ip":      schema.StringAttribute{MarkdownDescription: "Gateway IP for the route.", Required: true},
					},
				},

				PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
			},
			"classless_static_routes": schema.SetNestedAttribute{
				MarkdownDescription: "Classless static routes (option 121) that the client should install in its routing cache. When unset, Terraform keeps the value configured in OPNsense; a new reservation gets `[]`.",
				Optional:            true,
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"destination_network": schema.StringAttribute{MarkdownDescription: "Destination network in CIDR notation.", Required: true},
						"router_ip":           schema.StringAttribute{MarkdownDescription: "Gateway IP for the route.", Required: true},
					},
				},

				PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
			},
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

func dhcpv4ReservationDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "Configure DHCPv4 reservations for Kea.",

		Attributes: map[string]dschema.Attribute{
			"id": dschema.StringAttribute{
				MarkdownDescription: "UUID of the reservation.",
				Required:            true,
			},
			"subnet_id": dschema.StringAttribute{
				MarkdownDescription: "Subnet ID the reservation belongs to.",
				Computed:            true,
			},
			"ip_address": dschema.StringAttribute{
				MarkdownDescription: "IP address to offer to the client.",
				Computed:            true,
			},
			"mac_address": dschema.StringAttribute{
				MarkdownDescription: "MAC/Ether address of the client in question.",
				Computed:            true,
			},
			"hostname": dschema.StringAttribute{
				MarkdownDescription: "Hostname to offer to the client.",
				Computed:            true,
			},
			"options": dschema.SetAttribute{
				MarkdownDescription: "Set of custom option IDs offered to this client.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"client_id":     dschema.StringAttribute{MarkdownDescription: "Client identifier of the client.", Computed: true},
			"next_server":   dschema.StringAttribute{MarkdownDescription: "Next server IP address.", Computed: true},
			"routers":       dschema.SetAttribute{MarkdownDescription: "Default gateways offered to the client.", Computed: true, ElementType: types.StringType},
			"dns_servers":   dschema.SetAttribute{MarkdownDescription: "DNS servers offered to the client.", Computed: true, ElementType: types.StringType},
			"domain_name":   dschema.StringAttribute{MarkdownDescription: "Domain name offered to the client.", Computed: true},
			"domain_search": dschema.SetAttribute{MarkdownDescription: "Domain search list offered to the client.", Computed: true, ElementType: types.StringType},
			"ntp_servers":   dschema.SetAttribute{MarkdownDescription: "NTP servers offered to the client.", Computed: true, ElementType: types.StringType},
			"time_servers":  dschema.SetAttribute{MarkdownDescription: "RFC 868 time servers offered to the client.", Computed: true, ElementType: types.StringType},
			"tftp_server":   dschema.StringAttribute{MarkdownDescription: "TFTP server address or FQDN.", Computed: true},
			"tftp_bootfile": dschema.StringAttribute{MarkdownDescription: "Boot filename to request.", Computed: true},
			"static_routes": dschema.SetNestedAttribute{
				MarkdownDescription: "Static routes offered to the client.",
				Computed:            true,
				NestedObject: dschema.NestedAttributeObject{
					Attributes: map[string]dschema.Attribute{
						"destination_ip": dschema.StringAttribute{MarkdownDescription: "Destination IP address for the route.", Computed: true},
						"router_ip":      dschema.StringAttribute{MarkdownDescription: "Gateway IP for the route.", Computed: true},
					},
				},
			},
			"classless_static_routes": dschema.SetNestedAttribute{
				MarkdownDescription: "Classless static routes (option 121) offered to the client.",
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
}

func convertDhcpv4ReservationSchemaToStruct(d *dhcpv4ReservationResourceModel) (*kea.ReservationV4, error) {
	options := []string{}
	if !d.Options.IsNull() && !d.Options.IsUnknown() {
		options = tools.SetToStringSlice(d.Options)
	}

	return &kea.ReservationV4{
		Option:     api.SelectedMapList(options),
		ClientId:   d.ClientId.ValueString(),
		NextServer: d.NextServer.ValueString(),
		OptionData: kea.OptionDataV4{
			Routers:              setOrEmpty(d.Routers),
			StaticRoutes:         staticRoutesToString(d.StaticRoutes),
			ClasslessStaticRoute: classlessStaticRoutesToString(d.ClasslessStaticRoutes),
			DomainNameServers:    setOrEmpty(d.DomainNameServers),
			DomainName:           d.DomainName.ValueString(),
			DomainSearch:         setOrEmpty(d.DomainSearch),
			NtpServers:           setOrEmpty(d.NTPServers),
			TimeServers:          setOrEmpty(d.TimeServers),
			TftpServerName:       d.TFTPServer.ValueString(),
			BootFileName:         d.TFTPBootfile.ValueString(),
		},
		Subnet:      api.SelectedMap(d.SubnetId.ValueString()),
		IpAddress:   d.IpAddress.ValueString(),
		HwAddress:   d.MacAddress.ValueString(),
		Hostname:    d.Hostname.ValueString(),
		Description: d.Description.ValueString(),
	}, nil
}

func convertDhcpv4ReservationStructToSchema(d *kea.ReservationV4) (*dhcpv4ReservationResourceModel, error) {
	return &dhcpv4ReservationResourceModel{
		ClientId:              types.StringValue(d.ClientId),
		NextServer:            types.StringValue(d.NextServer),
		Routers:               tools.StringSliceToSet(d.OptionData.Routers),
		StaticRoutes:          staticRoutesFromString(d.OptionData.StaticRoutes),
		ClasslessStaticRoutes: classlessStaticRoutesFromString(d.OptionData.ClasslessStaticRoute),
		DomainNameServers:     tools.StringSliceToSet(d.OptionData.DomainNameServers),
		DomainName:            types.StringValue(d.OptionData.DomainName),
		DomainSearch:          tools.StringSliceToSet(d.OptionData.DomainSearch),
		NTPServers:            tools.StringSliceToSet(d.OptionData.NtpServers),
		TimeServers:           tools.StringSliceToSet(d.OptionData.TimeServers),
		TFTPServer:            types.StringValue(d.OptionData.TftpServerName),
		TFTPBootfile:          types.StringValue(d.OptionData.BootFileName),
		Options:               tools.StringSliceToSet(d.Option),
		SubnetId:              types.StringValue(d.Subnet.String()),
		IpAddress:             types.StringValue(d.IpAddress),
		MacAddress:            types.StringValue(d.HwAddress),
		Hostname:              types.StringValue(d.Hostname),
		Description:           types.StringValue(d.Description),
	}, nil
}
