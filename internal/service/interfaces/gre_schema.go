package interfaces

import (
	"github.com/browningluke/opnsense-go/pkg/interfaces"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type greResourceModel struct {
	LocalAddress        types.String `tfsdk:"local_address"`
	RemoteAddress       types.String `tfsdk:"remote_address"`
	TunnelLocalAddress  types.String `tfsdk:"tunnel_local_address"`
	TunnelRemoteAddress types.String `tfsdk:"tunnel_remote_address"`
	TunnelRemoteNet     types.Int64  `tfsdk:"tunnel_remote_net"`
	Description         types.String `tfsdk:"description"`
	Device              types.String `tfsdk:"device"`

	Id types.String `tfsdk:"id"`
}

func greResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "GRE tunnels (Interfaces > Devices > GRE). Assign the device with `opnsense_interfaces_assignment` to route over it.",
		Attributes: map[string]schema.Attribute{
			"local_address":         reqStr("Local endpoint: an interface such as `wan`, or a virtual IP."),
			"remote_address":        reqStr("Peer address where encapsulated gre packets will be sent."),
			"tunnel_local_address":  reqStr("Local gre tunnel endpoint."),
			"tunnel_remote_address": reqStr("Remote gre tunnel endpoint."),
			"tunnel_remote_net":     tunnelRemoteNet(),
			"description":           optStr(descrHelp, ""),
			"device":                computedStr("Device name assigned by OPNsense, e.g. `gre0`."),
			"id":                    computedStr("UUID of the tunnel."),
		},
	}
}

func convertGreSchemaToStruct(d *greResourceModel) (*interfaces.Gre, error) {
	return &interfaces.Gre{
		LocalAddress:        d.LocalAddress.ValueString(),
		RemoteAddress:       d.RemoteAddress.ValueString(),
		TunnelLocalAddress:  d.TunnelLocalAddress.ValueString(),
		TunnelRemoteAddress: d.TunnelRemoteAddress.ValueString(),
		TunnelRemoteNet:     tools.Int64ToString(d.TunnelRemoteNet.ValueInt64()),
		Description:         d.Description.ValueString(),
	}, nil
}

func convertGreStructToSchema(d *interfaces.Gre) (*greResourceModel, error) {
	return &greResourceModel{
		LocalAddress:        types.StringValue(d.LocalAddress),
		RemoteAddress:       types.StringValue(d.RemoteAddress),
		TunnelLocalAddress:  types.StringValue(d.TunnelLocalAddress),
		TunnelRemoteAddress: types.StringValue(d.TunnelRemoteAddress),
		TunnelRemoteNet:     tools.StringToInt64Null(d.TunnelRemoteNet),
		Description:         types.StringValue(d.Description),
		Device:              types.StringValue(d.Device),
	}, nil
}

func mergeGreWriteOnly(prior, read *greResourceModel) {}
