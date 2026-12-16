package kea

import (
	"strings"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/browningluke/terraform-provider-opnsense/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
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

// dhcpv6SubnetResourceModel describes the resource data model.
// dhcpv6SubnetModel holds the attributes shared by the resource and the data
// source.
type dhcpv6SubnetModel struct {
	Subnet      types.String `tfsdk:"subnet"`
	Allocator   types.String `tfsdk:"allocator"`
	PDAllocator types.String `tfsdk:"pd_allocator"`
	Pools       types.Set    `tfsdk:"pools"`
	Interface   types.String `tfsdk:"interface"`

	DynamicPrefix types.Bool `tfsdk:"dynamic_prefix"`
	AutoCollect   types.Bool `tfsdk:"auto_collect"`

	DnsServers   types.Set    `tfsdk:"dns_servers"`
	DomainSearch types.Set    `tfsdk:"domain_search"`
	V6Dnr        types.String `tfsdk:"v6_dnr"`

	SubnetId      types.Int64 `tfsdk:"subnet_id"`
	ValidLifetime types.Int64 `tfsdk:"valid_lifetime"`
	Options       types.Set   `tfsdk:"options"`

	subnetDdnsModel

	Description types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

// dhcpv6SubnetResourceModel describes the resource data model.
type dhcpv6SubnetResourceModel struct {
	dhcpv6SubnetModel
	subnetDdnsSecretModel
}

func dhcpv6SubnetResourceSchema() schema.Schema {
	s := schema.Schema{
		MarkdownDescription: "Configure DHCPv6 subnets for Kea.",

		Attributes: map[string]schema.Attribute{
			"subnet": schema.StringAttribute{
				MarkdownDescription: "IPv6 Subnet (e.g. `\"2001:db8::/64\"`). Required unless `dynamic_prefix` is enabled, and must be empty when it is (the subnet then comes from the tracked prefix). Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
				Validators: []validator.String{
					validators.RequiredWhenBool(path.MatchRoot("dynamic_prefix"), false),
				},
			},
			"dynamic_prefix": schema.BoolAttribute{
				MarkdownDescription: "When enabled, the identity association prefix allocated to `interface` is used and the subnet and pools are generated automatically. DHCP options that are not auto collected are unaffected by prefix changes. Requires an interface with `ipv6_type = \"idassoc6\"`; `subnet` and `pools` must be empty. When unset, Terraform keeps the value configured in OPNsense; a new subnet gets `false`.",
				Optional:            true,
				Computed:            true,

				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"auto_collect": schema.BoolAttribute{
				MarkdownDescription: "When enabled, option data such as DNS servers is updated automatically from the interface settings; with a dynamic prefix this also sets the correct primary IP address. `dns_servers` and `domain_search` must be empty. When unset, Terraform keeps the value configured in OPNsense; a new subnet gets `false`.",
				Optional:            true,
				Computed:            true,

				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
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
			"domain_search": schema.SetAttribute{
				MarkdownDescription: "Domain search list. Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"v6_dnr": schema.StringAttribute{
				MarkdownDescription: "DNR (Discovery of Network-designated Resolvers) option, see the Kea documentation for option `v6-dnr`. When unset, Terraform keeps the value configured in OPNsense; a new subnet gets `\"\"`.",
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
			"valid_lifetime": schema.Int64Attribute{
				MarkdownDescription: "Valid lifetime of the leases in this subnet, in seconds. Set to `-1` to use the server-wide `valid_lifetime`. When unset, Terraform keeps the value configured in OPNsense; a new subnet gets `-1`.",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.Int64{int64validator.AtLeast(-1)},
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"options": schema.SetAttribute{
				MarkdownDescription: "Set of custom option IDs (`opnsense_kea_dhcpv6_option`) to offer to the clients of this subnet. When unset, Terraform keeps the value configured in OPNsense; a new subnet gets `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,

				PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
			},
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
	for k, v := range subnetDdnsResourceAttributes() {
		s.Attributes[k] = v
	}
	return s
}

func dhcpv6SubnetDataSourceSchema() dschema.Schema {
	s := dschema.Schema{
		MarkdownDescription: "Configure DHCPv6 subnets for Kea.",

		Attributes: map[string]dschema.Attribute{
			"id": dschema.StringAttribute{
				MarkdownDescription: "UUID of the subnet.",
				Required:            true,
			},
			"subnet": dschema.StringAttribute{
				MarkdownDescription: "IPv6 Subnet (empty when `dynamic_prefix` is enabled).",
				Computed:            true,
			},
			"dynamic_prefix": dschema.BoolAttribute{
				MarkdownDescription: "Whether the subnet and pools are generated from the interface's identity association prefix.",
				Computed:            true,
			},
			"auto_collect": dschema.BoolAttribute{
				MarkdownDescription: "Whether option data is updated automatically from the interface settings.",
				Computed:            true,
			},
			"allocator": dschema.StringAttribute{
				MarkdownDescription: "Address allocator in use.",
				Computed:            true,
			},
			"pd_allocator": dschema.StringAttribute{
				MarkdownDescription: "Prefix delegation allocator in use.",
				Computed:            true,
			},
			"pools": dschema.SetAttribute{
				MarkdownDescription: "Set of address pools.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"interface": dschema.StringAttribute{
				MarkdownDescription: "Interface to listen on.",
				Computed:            true,
			},
			"dns_servers": dschema.SetAttribute{
				MarkdownDescription: "DNS servers offered.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"domain_search": dschema.SetAttribute{
				MarkdownDescription: "Domain search list.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"v6_dnr":         dschema.StringAttribute{MarkdownDescription: "DNR (Discovery of Network-designated Resolvers) option.", Computed: true},
			"subnet_id":      dschema.Int64Attribute{MarkdownDescription: "ID used to identify this subnet and its leases.", Computed: true},
			"valid_lifetime": dschema.Int64Attribute{MarkdownDescription: "Valid lifetime of the leases in seconds (`-1` uses the server-wide value).", Computed: true},
			"options":        dschema.SetAttribute{MarkdownDescription: "Set of custom DHCPv6 option IDs offered to the clients of this subnet.", Computed: true, ElementType: types.StringType},
			"description": dschema.StringAttribute{
				MarkdownDescription: "Optional description.",
				Computed:            true,
			},
		},
	}
	for k, v := range subnetDdnsDataSourceAttributes() {
		s.Attributes[k] = v
	}
	return s
}

func convertDhcpv6SubnetSchemaToStruct(d *dhcpv6SubnetModel) (*kea.SubnetV6, error) {
	// Unset subnet_id lets OPNsense assign the next free ID.
	subnetId := ""
	if !d.SubnetId.IsNull() && !d.SubnetId.IsUnknown() {
		subnetId = tools.Int64ToString(d.SubnetId.ValueInt64())
	}
	options := []string{}
	if !d.Options.IsNull() && !d.Options.IsUnknown() {
		options = tools.SetToStringSlice(d.Options)
	}
	ddns := d.subnetDdnsModel.toFields()

	return &kea.SubnetV6{
		SubnetId:                   subnetId,
		ValidLifetime:              int64OrUnset(d.ValidLifetime),
		Option:                     api.SelectedMapList(options),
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
		Subnet:                     d.Subnet.ValueString(),
		Allocator:                  api.SelectedMap(d.Allocator.ValueString()),
		PDAllocator:                api.SelectedMap(d.PDAllocator.ValueString()),
		Pools:                      tools.SetToString(d.Pools, "\n"),
		Interface:                  api.SelectedMap(d.Interface.ValueString()),
		DynamicPrefix:              tools.BoolToString(d.DynamicPrefix.ValueBool()),
		OptionDataAutoCollect:      tools.BoolToString(d.AutoCollect.ValueBool()),
		OptionData: kea.OptionDataV6{
			DomainNameServers: tools.SetToStringSlice(d.DnsServers),
			DomainSearch:      tools.SetToStringSlice(d.DomainSearch),
			V6Dnr:             d.V6Dnr.ValueString(),
		},
		Description: d.Description.ValueString(),
	}, nil
}

func convertDhcpv6SubnetStructToSchema(d *kea.SubnetV6) (*dhcpv6SubnetModel, error) {
	return &dhcpv6SubnetModel{
		V6Dnr:         types.StringValue(d.OptionData.V6Dnr),
		SubnetId:      tools.StringToInt64Null(d.SubnetId),
		ValidLifetime: types.Int64Value(tools.StringToInt64(d.ValidLifetime)),
		Options:       tools.StringSliceToSet(d.Option),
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
		Subnet:        types.StringValue(d.Subnet),
		Allocator:     types.StringValue(d.Allocator.String()),
		PDAllocator:   types.StringValue(d.PDAllocator.String()),
		Pools:         tools.StringSliceToSet(strings.Split(d.Pools, "\n")),
		Interface:     types.StringValue(d.Interface.String()),
		DynamicPrefix: types.BoolValue(tools.StringToBool(d.DynamicPrefix)),
		AutoCollect:   types.BoolValue(tools.StringToBool(d.OptionDataAutoCollect)),
		DnsServers:    tools.StringSliceToSet(d.OptionData.DomainNameServers),
		DomainSearch:  tools.StringSliceToSet(d.OptionData.DomainSearch),
		Description:   types.StringValue(d.Description),
	}, nil
}
