package interfaces

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/interfaces"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// settingsID is the fixed ID of the opnsense_interfaces_settings singleton.
const settingsID = "interfaces_settings"

type settingsResourceModel struct {
	DisableChecksumOffloading     types.Bool   `tfsdk:"disable_checksum_offloading"`
	DisableSegmentationOffloading types.Bool   `tfsdk:"disable_segmentation_offloading"`
	DisableLargeReceiveOffloading types.Bool   `tfsdk:"disable_large_receive_offloading"`
	VlanHwFilter                  types.String `tfsdk:"vlan_hw_filter"`
	DisableIpv6                   types.Bool   `tfsdk:"disable_ipv6"`
	Dhcp6NoRelease                types.Bool   `tfsdk:"dhcp6_no_release"`
	Dhcp6Debug                    types.Bool   `tfsdk:"dhcp6_debug"`
	Dhcp6Duid                     types.String `tfsdk:"dhcp6_duid"`
	Dhcp6RaTimeout                types.Int64  `tfsdk:"dhcp6_ra_timeout"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	const keep = " Unset keeps the current value."
	keepBool := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{MarkdownDescription: desc + keep, Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}}
	}

	return schema.Schema{
		MarkdownDescription: "Global interface settings (Interfaces > Settings): hardware offloading, VLAN hardware filtering and the IPv6/DHCPv6 client options.\n\n" +
			"~> **Warning:** every change runs a networking reload (`pluginctl -c networking_reload`), which reconfigures all interfaces, including the one you reach the API through.\n\n" +
			"This is a singleton: import it with the ID `" + settingsID + "`. Destroying it only removes it from state.",

		Attributes: map[string]schema.Attribute{
			"disable_checksum_offloading":      keepBool("Checking this option will disable hardware checksum offloading. Checksum offloading is broken in some hardware, particularly some Realtek cards. Rarely, drivers may have problems with checksum offloading and some specific NICs. OPNsense defaults to `true`."),
			"disable_segmentation_offloading":  keepBool("Checking this option will disable hardware TCP segmentation offloading (TSO, TSO4, TSO6). This offloading is broken in some hardware drivers, and may impact performance with some specific NICs. OPNsense defaults to `true`."),
			"disable_large_receive_offloading": keepBool("Checking this option will disable hardware large receive offloading (LRO). This offloading is broken in some hardware drivers, and may impact performance with some specific NICs. OPNsense defaults to `true`."),
			"vlan_hw_filter":                   vlanHwFilterAttribute("Set usage of VLAN hardware filtering. This hardware acceleration may be broken in a particular device driver, or may impact performance. One of `enabled`, `disabled` or `default` (leave the driver default). OPNsense defaults to `default`." + keep),
			"disable_ipv6":                     keepBool("If checked, IPv6 interface configuration will be ignored and all forwarding traffic will be blocked. Use with care. OPNsense defaults to `false`."),
			"dhcp6_no_release":                 keepBool("Do not send a release message on client exit to prevent the release of an allocated address or prefix on the server. OPNsense defaults to `false`."),
			"dhcp6_debug":                      keepBool("Modify logging for IPv6 clients to give full diagnostics. OPNsense defaults to `false`."),
			"dhcp6_duid": schema.StringAttribute{
				MarkdownDescription: "This field can be used to enter an explicit DUID for use by the system IPv6 DHCP client(s). The DUID is a persistent, globally unique identifier that DHCPv6 uses to identify this device independently of the interfaces. Hex bytes separated by colons. `\"\"` lets OPNsense generate one." + keep,
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"dhcp6_ra_timeout": schema.Int64Attribute{
				MarkdownDescription: "Router advertisement timeout in seconds. Reload without advertisements after timeout. Can be adjusted to fit ISP timing. `0` completely disables the timeout. OPNsense defaults to `10`." + keep,
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
				Validators:          []validator.Int64{int64validator.AtLeast(0)},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Fixed identifier of the singleton, always `" + settingsID + "`.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

// vlanHwFilterValues maps the Terraform value to the option key OPNsense stores.
var vlanHwFilterValues = map[string]string{"enabled": "0", "disabled": "1", "default": "2"}

func vlanHwFilterAttribute(desc string) schema.StringAttribute {
	return schema.StringAttribute{
		MarkdownDescription: desc,
		Optional:            true,
		Computed:            true,
		PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		Validators:          []validator.String{stringvalidator.OneOf("enabled", "disabled", "default")},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*interfaces.GlobalSettings, error) {
	return &interfaces.GlobalSettings{
		DisableChecksumOffloading:     tools.BoolToString(d.DisableChecksumOffloading.ValueBool()),
		DisableSegmentationOffloading: tools.BoolToString(d.DisableSegmentationOffloading.ValueBool()),
		DisableLargeReceiveOffloading: tools.BoolToString(d.DisableLargeReceiveOffloading.ValueBool()),
		DisableVlanHwFilter:           api.SelectedMap(toWire(vlanHwFilterValues, d.VlanHwFilter.ValueString())),
		DisableIpv6:                   tools.BoolToString(d.DisableIpv6.ValueBool()),
		Dhcp6NoRelease:                tools.BoolToString(d.Dhcp6NoRelease.ValueBool()),
		Dhcp6Debug:                    tools.BoolToString(d.Dhcp6Debug.ValueBool()),
		Dhcp6Duid:                     d.Dhcp6Duid.ValueString(),
		Dhcp6RaTimeout:                tools.Int64ToString(d.Dhcp6RaTimeout.ValueInt64()),
	}, nil
}

func convertSettingsStructToSchema(d *interfaces.GlobalSettings) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		DisableChecksumOffloading:     types.BoolValue(tools.StringToBool(d.DisableChecksumOffloading)),
		DisableSegmentationOffloading: types.BoolValue(tools.StringToBool(d.DisableSegmentationOffloading)),
		DisableLargeReceiveOffloading: types.BoolValue(tools.StringToBool(d.DisableLargeReceiveOffloading)),
		VlanHwFilter:                  types.StringValue(fromWire(vlanHwFilterValues, d.DisableVlanHwFilter.String())),
		DisableIpv6:                   types.BoolValue(tools.StringToBool(d.DisableIpv6)),
		Dhcp6NoRelease:                types.BoolValue(tools.StringToBool(d.Dhcp6NoRelease)),
		Dhcp6Debug:                    types.BoolValue(tools.StringToBool(d.Dhcp6Debug)),
		Dhcp6Duid:                     types.StringValue(d.Dhcp6Duid),
		Dhcp6RaTimeout:                types.Int64Value(tools.StringToInt64(d.Dhcp6RaTimeout)),
		Id:                            types.StringValue(settingsID),
	}, nil
}

// toWire and fromWire translate between Terraform values and option keys;
// unknown values pass through unchanged.
func toWire(m map[string]string, v string) string {
	if w, ok := m[v]; ok {
		return w
	}
	return v
}

func fromWire(m map[string]string, w string) string {
	for k, v := range m {
		if v == w {
			return k
		}
	}
	return w
}
