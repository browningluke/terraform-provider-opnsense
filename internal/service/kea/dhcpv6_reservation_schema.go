package kea

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// dhcpv6ReservationResourceModel describes the resource data model.
type dhcpv6ReservationResourceModel struct {
	SubnetId types.String `tfsdk:"subnet_id"`

	IpAddress    types.String `tfsdk:"ip_address"`
	DUID         types.String `tfsdk:"duid"`
	Hostname     types.String `tfsdk:"hostname"`
	DomainSearch types.List   `tfsdk:"domain_search"`

	HwAddress types.String `tfsdk:"hw_address"`
	Prefix    types.String `tfsdk:"prefix"`
	Options   types.Set    `tfsdk:"options"`

	Description types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func dhcpv6ReservationResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Configure DHCPv6 reservations for Kea.",

		Attributes: map[string]schema.Attribute{
			"subnet_id": schema.StringAttribute{
				MarkdownDescription: "Subnet ID the reservation belongs to.",
				Required:            true,
			},
			"ip_address": schema.StringAttribute{
				MarkdownDescription: "IPv6 address to offer to the client.",
				Required:            true,
			},
			"duid": schema.StringAttribute{
				MarkdownDescription: "DHCP Unique Identifier (DUID) of the client. Set either this or `hw_address`, not both. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"hw_address": keaComputedString("MAC/Ether address of the client in question, although for IPv6 usually a DUID is used, we can specify an ether address instead. Set either this or `duid`, not both."),
			"prefix":     keaComputedString("Prefix to offer to the client (e.g. `\"2001:db8:0:100::/56\"`). This is relevant for reserving a prefix delegation, for a simple IP address reservation this is not used."),
			"options":    keaComputedSet("Select custom DHCPv6 options (`opnsense_kea_dhcpv6_option` IDs) to offer to the client. OPNsense only accepts them on a reservation by `duid`."),
			"hostname": schema.StringAttribute{
				MarkdownDescription: "Hostname to offer to the client. Defaults to `\"\"`.",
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
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description.",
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

func convertDhcpv6ReservationSchemaToStruct(d *dhcpv6ReservationResourceModel) (*kea.ReservationV6, error) {
	return &kea.ReservationV6{
		Subnet:       api.SelectedMap(d.SubnetId.ValueString()),
		IpAddress:    d.IpAddress.ValueString(),
		DUID:         d.DUID.ValueString(),
		Hostname:     d.Hostname.ValueString(),
		DomainSearch: tools.ListToStringSlice(d.DomainSearch),
		HwAddress:    d.HwAddress.ValueStringPointer(),
		Prefix:       d.Prefix.ValueStringPointer(),
		Option:       setPtr(d.Options),
		Description:  d.Description.ValueString(),
	}, nil
}

func convertDhcpv6ReservationStructToSchema(d *kea.ReservationV6) (*dhcpv6ReservationResourceModel, error) {
	return &dhcpv6ReservationResourceModel{
		SubnetId:     types.StringValue(d.Subnet.String()),
		IpAddress:    types.StringValue(d.IpAddress),
		DUID:         types.StringValue(d.DUID),
		Hostname:     types.StringValue(d.Hostname),
		DomainSearch: tools.StringSliceToList(d.DomainSearch),
		HwAddress:    types.StringValue(deref(d.HwAddress)),
		Prefix:       types.StringValue(deref(d.Prefix)),
		Options:      tools.StringSliceToSet(deref(d.Option)),
		Description:  types.StringValue(d.Description),
	}, nil
}
