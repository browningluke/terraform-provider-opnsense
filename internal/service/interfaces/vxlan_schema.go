package interfaces

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/interfaces"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type vxlanResourceModel struct {
	Vni           types.Int64  `tfsdk:"vni"`
	LocalAddress  types.String `tfsdk:"local_address"`
	LocalPort     types.Int64  `tfsdk:"local_port"`
	RemoteAddress types.String `tfsdk:"remote_address"`
	RemotePort    types.Int64  `tfsdk:"remote_port"`
	Group         types.String `tfsdk:"group"`
	Interface     types.String `tfsdk:"interface"`
	Device        types.String `tfsdk:"device"`

	Id types.String `tfsdk:"id"`
}

func vxlanPort(desc string) schema.Int64Attribute {
	return schema.Int64Attribute{
		MarkdownDescription: desc,
		Optional:            true,
		Validators:          []validator.Int64{int64validator.Between(1, 65535)},
	}
}

func vxlanResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "VXLAN interfaces (Interfaces > Devices > VXLAN). Set either `remote_address` (unicast) or `group` (multicast).",
		Attributes: map[string]schema.Attribute{
			"vni": schema.Int64Attribute{
				MarkdownDescription: "VXLAN Network Identifier (VNI) that identifies the virtual network segment membership of the interface. Accepts `0` to `16777215`.",
				Required:            true,
				Validators:          []validator.Int64{int64validator.Between(0, 16777215)},
			},
			"local_address":  reqStr("The source address used in the encapsulating IPv4/IPv6 header. The address should already be assigned to an existing interface. When the interface is configured in unicast mode, the listening socket is bound to this address."),
			"local_port":     vxlanPort("Define the port to be used. This is the local UDP port; unset uses `4789`."),
			"remote_address": optStr("The interface can be configured in a unicast, or point-to-point, mode to create a tunnel between two hosts. This is the IP address of the remote end of the tunnel.", ""),
			"remote_port":    vxlanPort("Define the port to be used. This is the remote UDP port; unset uses `4789`."),
			"group":          optStr("The interface can be configured in a multicast mode to create a virtual network of hosts. This is the IP multicast group address the interface will join.", ""),
			"interface":      optStr("When the interface is configured in multicast mode, the dev interface is used to transmit IP multicast packets. Takes an interface identifier, e.g. `wan`.", ""),
			"device":         computedStr("Device name assigned by OPNsense, e.g. `vxlan1`."),
			"id":             computedStr("UUID of the VXLAN."),
		},
	}
}

func convertVxlanSchemaToStruct(d *vxlanResourceModel) (*interfaces.Vxlan, error) {
	// An empty port means OPNsense's default (4789).
	port := func(v types.Int64) string {
		if v.IsNull() || v.IsUnknown() {
			return ""
		}
		return tools.Int64ToString(v.ValueInt64())
	}
	return &interfaces.Vxlan{
		VxlanId:    tools.Int64ToString(d.Vni.ValueInt64()),
		Local:      d.LocalAddress.ValueString(),
		LocalPort:  port(d.LocalPort),
		Remote:     d.RemoteAddress.ValueString(),
		RemotePort: port(d.RemotePort),
		Group:      d.Group.ValueString(),
		Device:     api.SelectedMap(d.Interface.ValueString()),
	}, nil
}

func convertVxlanStructToSchema(d *interfaces.Vxlan) (*vxlanResourceModel, error) {
	return &vxlanResourceModel{
		Vni:           tools.StringToInt64Null(d.VxlanId),
		LocalAddress:  types.StringValue(d.Local),
		LocalPort:     tools.StringToInt64Null(d.LocalPort),
		RemoteAddress: types.StringValue(d.Remote),
		RemotePort:    tools.StringToInt64Null(d.RemotePort),
		Group:         types.StringValue(d.Group),
		Interface:     types.StringValue(d.Device.String()),
		Device:        types.StringValue("vxlan" + d.DeviceId),
	}, nil
}

func mergeVxlanWriteOnly(prior, read *vxlanResourceModel) {}
