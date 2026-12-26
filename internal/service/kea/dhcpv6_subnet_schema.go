package kea

import (
	"strings"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// dhcpv6SubnetResourceModel describes the resource data model.
type dhcpv6SubnetResourceModel struct {
	Subnet      types.String `tfsdk:"subnet"`
	Allocator   types.String `tfsdk:"allocator"`
	PDAllocator types.String `tfsdk:"pd_allocator"`
	Pools       types.Set    `tfsdk:"pools"`
	Interface   types.String `tfsdk:"interface"`

	DnsServers   types.Set  `tfsdk:"dns_servers"`
	DomainSearch types.List `tfsdk:"domain_search"`

	AutoCollect   types.Bool   `tfsdk:"auto_collect"`
	V6Dnr         types.String `tfsdk:"v6_dnr"`
	ValidLifetime types.Int64  `tfsdk:"valid_lifetime"`
	SubnetId      types.Int64  `tfsdk:"subnet_id"`
	Options       types.Set    `tfsdk:"options"`

	subnetDdnsModel

	Description types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func dhcpv6SubnetResourceSchema() schema.Schema {
	s := schema.Schema{
		MarkdownDescription: "Configure DHCPv6 subnets for Kea.",

		Attributes: map[string]schema.Attribute{
			"subnet": schema.StringAttribute{
				MarkdownDescription: "IPv6 Subnet (e.g. `\"2001:db8::/64\"`).",
				Required:            true,
			},
			"allocator": schema.StringAttribute{
				MarkdownDescription: "Address allocator to use. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"pd_allocator": schema.StringAttribute{
				MarkdownDescription: "Prefix delegation allocator. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"pools": schema.SetAttribute{
				MarkdownDescription: "Set of address pools (e.g. `\"2001:db8::100 - 2001:db8::200\"`). Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"interface": schema.StringAttribute{
				MarkdownDescription: "Interface to listen on. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"dns_servers": schema.SetAttribute{
				MarkdownDescription: "DNS servers to offer. Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"domain_search": schema.ListAttribute{
				MarkdownDescription: "Specifies a search list of Domain Names to be used by the client to locate not-fully-qualified domain names. Clients try them in the given order. Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             listdefault.StaticValue(tools.EmptyListValue(types.StringType)),
			},
			"auto_collect": keaComputedBool("Automatically update option data for relevant attributes such as dns servers when applying settings from the gui."),
			"v6_dnr":       keaComputedString("DNR (Discovery of Network-designated Resolvers) option content, only single backslashes required. See the Kea documentation for option `v6-dnr` to understand the syntax."),
			"valid_lifetime": keaComputedInt64("Valid lifetime for this subnet scope, in seconds. `-1` inherits the Kea DHCPv6 `valid_lifetime`.",
				int64validator.AtLeast(-1)),
			"subnet_id": keaComputedInt64("ID used to identify this subnet and its leases in the running configuration. OPNsense assigns the next free ID when it is not set. `-1` on OPNsense versions before 26.7.2, which have no subnet IDs.",
				int64validator.Any(int64validator.OneOf(-1), int64validator.Between(1, 4294967294))),
			"options": keaComputedSet("Select custom DHCPv6 options (`opnsense_kea_dhcpv6_option` IDs) to offer to the clients."),
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description.",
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
	subnetDdnsAttributes(s.Attributes, "8.b.d.0.1.0.0.2.ip6.arpa.")
	return s
}

func convertDhcpv6SubnetSchemaToStruct(d *dhcpv6SubnetResourceModel) (*kea.SubnetV6, error) {
	return &kea.SubnetV6{
		Subnet:      d.Subnet.ValueString(),
		Allocator:   api.SelectedMap(d.Allocator.ValueString()),
		PDAllocator: api.SelectedMap(d.PDAllocator.ValueString()),
		Pools:       tools.SetToString(d.Pools, "\n"),
		Interface:   api.SelectedMap(d.Interface.ValueString()),
		OptionData: kea.OptionDataV6{
			DomainNameServers: tools.SetToStringSlice(d.DnsServers),
			DomainSearch:      tools.ListToStringSlice(d.DomainSearch),
			V6Dnr:             d.V6Dnr.ValueStringPointer(),
		},
		OptionDataAutoCollect: tools.BoolToString(d.AutoCollect.ValueBool()),
		ValidLifetime:         int64Ptr(d.ValidLifetime),
		SubnetId:              int64OrUnset(d.SubnetId),
		Option:                setPtr(d.Options),
		Description:           d.Description.ValueString(),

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

func convertDhcpv6SubnetStructToSchema(d *kea.SubnetV6) (*dhcpv6SubnetResourceModel, error) {
	return &dhcpv6SubnetResourceModel{
		Subnet:       types.StringValue(d.Subnet),
		Allocator:    types.StringValue(d.Allocator.String()),
		PDAllocator:  types.StringValue(d.PDAllocator.String()),
		Pools:        tools.StringSliceToSet(strings.Split(d.Pools, "\n")),
		Interface:    types.StringValue(d.Interface.String()),
		DnsServers:   tools.StringSliceToSet(d.OptionData.DomainNameServers),
		DomainSearch: tools.StringSliceToList(d.OptionData.DomainSearch),
		Description:  types.StringValue(d.Description),

		AutoCollect:   types.BoolValue(tools.StringToBool(d.OptionDataAutoCollect)),
		V6Dnr:         types.StringValue(deref(d.OptionData.V6Dnr)),
		ValidLifetime: types.Int64Value(tools.StringToInt64(deref(d.ValidLifetime))),
		SubnetId:      types.Int64Value(tools.StringToInt64(d.SubnetId)),
		Options:       tools.StringSliceToSet(deref(d.Option)),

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
	}, nil
}
