package interfaces

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/interfaces"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// globalSettingsID is the fixed ID of the opnsense_interfaces_settings singleton.
const globalSettingsID = "interfaces_settings"

// globalSettingsResourceModel describes the resource data model.
type globalSettingsResourceModel struct {
	DisableChecksumOffloading     types.Bool   `tfsdk:"disable_checksum_offloading"`
	DisableSegmentationOffloading types.Bool   `tfsdk:"disable_segmentation_offloading"`
	DisableLargeReceiveOffloading types.Bool   `tfsdk:"disable_large_receive_offloading"`
	DisableVlanHwFilter           types.String `tfsdk:"disable_vlan_hw_filter"`
	DisableIpv6                   types.Bool   `tfsdk:"disable_ipv6"`
	Dhcp6NoRelease                types.Bool   `tfsdk:"dhcp6_no_release"`
	Dhcp6Debug                    types.Bool   `tfsdk:"dhcp6_debug"`
	Dhcp6Duid                     types.String `tfsdk:"dhcp6_duid"`
	Dhcp6RaTimeout                types.Int64  `tfsdk:"dhcp6_ra_timeout"`

	Id types.String `tfsdk:"id"`
}

func globalSettingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Configure the global interface settings (Interfaces > Settings): hardware offloading defaults and IPv6 client options.\n\n" +
			"Every update applies the settings with a networking reload, which reconfigures all interfaces (expect a short interruption).\n\n" +
			"This is a singleton resource: it cannot be created or destroyed, only imported and updated. Import it with the ID `" + globalSettingsID + "`. Removing it from the configuration only removes it from state.",
		Version: 1,

		Attributes: map[string]schema.Attribute{
			"disable_checksum_offloading": schema.BoolAttribute{
				MarkdownDescription: "When enabled, hardware checksum offloading is disabled. Checksum offloading is broken in some hardware, particularly some Realtek cards. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"disable_segmentation_offloading": schema.BoolAttribute{
				MarkdownDescription: "When enabled, hardware TCP segmentation offloading (TSO, TSO4, TSO6) is disabled. This offloading is broken in some hardware drivers. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"disable_large_receive_offloading": schema.BoolAttribute{
				MarkdownDescription: "When enabled, hardware large receive offloading (LRO) is disabled. This offloading is broken in some hardware drivers. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"disable_vlan_hw_filter": schema.StringAttribute{
				MarkdownDescription: "VLAN hardware filtering: `0` enables it, `1` disables it, `2` leaves the driver default. Defaults to `\"2\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("2"),
				Validators:          []validator.String{stringvalidator.OneOf("0", "1", "2")},
			},
			"disable_ipv6": schema.BoolAttribute{
				MarkdownDescription: "When enabled, IPv6 interface configuration is ignored and all forwarding IPv6 traffic is blocked. Use with care. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"dhcp6_no_release": schema.BoolAttribute{
				MarkdownDescription: "When enabled, the DHCPv6 client does not send a release message on exit, so the allocated address or prefix is not released on the server. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"dhcp6_debug": schema.BoolAttribute{
				MarkdownDescription: "When enabled, the IPv6 clients log full diagnostics. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"dhcp6_duid": schema.StringAttribute{
				MarkdownDescription: "Explicit DHCP Unique Identifier (DUID) for the system IPv6 DHCP client(s), as colon-separated hex bytes (e.g. LL: `00:03:00:01` followed by a MAC address). Leave unset to let OPNsense generate one.",
				Optional:            true,
			},
			"dhcp6_ra_timeout": schema.Int64Attribute{
				MarkdownDescription: "Router advertisement timeout in seconds: reload without advertisements after this timeout. `0` disables the timeout. Defaults to `10`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(10),
				Validators:          []validator.Int64{int64validator.AtLeast(0)},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Fixed identifier of the singleton, always `" + globalSettingsID + "`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func globalSettingsDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "Read the global interface settings (Interfaces > Settings).",

		Attributes: map[string]dschema.Attribute{
			"disable_checksum_offloading": dschema.BoolAttribute{
				MarkdownDescription: "Whether hardware checksum offloading is disabled.",
				Computed:            true,
			},
			"disable_segmentation_offloading": dschema.BoolAttribute{
				MarkdownDescription: "Whether hardware TCP segmentation offloading is disabled.",
				Computed:            true,
			},
			"disable_large_receive_offloading": dschema.BoolAttribute{
				MarkdownDescription: "Whether hardware large receive offloading is disabled.",
				Computed:            true,
			},
			"disable_vlan_hw_filter": dschema.StringAttribute{
				MarkdownDescription: "VLAN hardware filtering: `0` enabled, `1` disabled, `2` driver default.",
				Computed:            true,
			},
			"disable_ipv6": dschema.BoolAttribute{
				MarkdownDescription: "Whether IPv6 interface configuration is ignored and forwarding IPv6 traffic is blocked.",
				Computed:            true,
			},
			"dhcp6_no_release": dschema.BoolAttribute{
				MarkdownDescription: "Whether the DHCPv6 client skips the release message on exit.",
				Computed:            true,
			},
			"dhcp6_debug": dschema.BoolAttribute{
				MarkdownDescription: "Whether the IPv6 clients log full diagnostics.",
				Computed:            true,
			},
			"dhcp6_duid": dschema.StringAttribute{
				MarkdownDescription: "Explicit DHCP Unique Identifier (DUID) for the system IPv6 DHCP client(s).",
				Computed:            true,
			},
			"dhcp6_ra_timeout": dschema.Int64Attribute{
				MarkdownDescription: "Router advertisement timeout in seconds.",
				Computed:            true,
			},
			"id": dschema.StringAttribute{
				MarkdownDescription: "Fixed identifier, always `" + globalSettingsID + "`.",
				Computed:            true,
			},
		},
	}
}

func convertGlobalSettingsSchemaToStruct(d *globalSettingsResourceModel) *interfaces.GlobalSettings {
	return &interfaces.GlobalSettings{
		DisableChecksumOffloading:     tools.BoolToString(d.DisableChecksumOffloading.ValueBool()),
		DisableSegmentationOffloading: tools.BoolToString(d.DisableSegmentationOffloading.ValueBool()),
		DisableLargeReceiveOffloading: tools.BoolToString(d.DisableLargeReceiveOffloading.ValueBool()),
		DisableVlanHwFilter:           api.SelectedMap(d.DisableVlanHwFilter.ValueString()),
		DisableIpv6:                   tools.BoolToString(d.DisableIpv6.ValueBool()),
		Dhcp6NoRelease:                tools.BoolToString(d.Dhcp6NoRelease.ValueBool()),
		Dhcp6Debug:                    tools.BoolToString(d.Dhcp6Debug.ValueBool()),
		Dhcp6Duid:                     d.Dhcp6Duid.ValueString(),
		Dhcp6RaTimeout:                tools.Int64ToString(d.Dhcp6RaTimeout.ValueInt64()),
	}
}

func convertGlobalSettingsStructToSchema(d *interfaces.GlobalSettings) *globalSettingsResourceModel {
	// Required fields with a model default; fall back to it if the API leaves them empty.
	raTimeout := int64(10)
	if d.Dhcp6RaTimeout != "" {
		raTimeout = tools.StringToInt64(d.Dhcp6RaTimeout)
	}

	return &globalSettingsResourceModel{
		DisableChecksumOffloading:     types.BoolValue(tools.StringToBool(d.DisableChecksumOffloading)),
		DisableSegmentationOffloading: types.BoolValue(tools.StringToBool(d.DisableSegmentationOffloading)),
		DisableLargeReceiveOffloading: types.BoolValue(tools.StringToBool(d.DisableLargeReceiveOffloading)),
		DisableVlanHwFilter:           stringOrDefault(d.DisableVlanHwFilter.String(), "2"),
		DisableIpv6:                   types.BoolValue(tools.StringToBool(d.DisableIpv6)),
		Dhcp6NoRelease:                types.BoolValue(tools.StringToBool(d.Dhcp6NoRelease)),
		Dhcp6Debug:                    types.BoolValue(tools.StringToBool(d.Dhcp6Debug)),
		Dhcp6Duid:                     tools.StringOrNull(d.Dhcp6Duid),
		Dhcp6RaTimeout:                types.Int64Value(raTimeout),
		Id:                            types.StringValue(globalSettingsID),
	}
}
