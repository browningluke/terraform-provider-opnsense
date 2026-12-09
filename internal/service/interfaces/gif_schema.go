package interfaces

import (
	"github.com/browningluke/opnsense-go/pkg/interfaces"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type gifResourceModel struct {
	LocalAddress        types.String `tfsdk:"local_address"`
	RemoteAddress       types.String `tfsdk:"remote_address"`
	TunnelLocalAddress  types.String `tfsdk:"tunnel_local_address"`
	TunnelRemoteAddress types.String `tfsdk:"tunnel_remote_address"`
	TunnelRemoteNet     types.Int64  `tfsdk:"tunnel_remote_net"`
	Description         types.String `tfsdk:"description"`
	EcnFriendly         types.Bool   `tfsdk:"ecn_friendly"`
	IngressFiltering    types.Bool   `tfsdk:"ingress_filtering"`
	Ipv6MtuClamp        types.Bool   `tfsdk:"ipv6_mtu_clamp"`
	Device              types.String `tfsdk:"device"`

	Id types.String `tfsdk:"id"`
}

// tunnelRemoteNet is shared by the gif and gre resources.
func tunnelRemoteNet() schema.Int64Attribute {
	return schema.Int64Attribute{
		MarkdownDescription: "Netmask [ipv4] or prefix [ipv6] to use for this tunnel, as a prefix length from `1` to `128`. Defaults to `32`.",
		Optional:            true,
		Computed:            true,
		Default:             int64default.StaticInt64(32),
		Validators:          []validator.Int64{int64validator.Between(1, 128)},
	}
}

func gifResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "GIF (IP-in-IP) tunnels (Interfaces > Devices > GIF). Assign the device with `opnsense_interfaces_assignment` to route over it.",
		Attributes: map[string]schema.Attribute{
			"local_address":         reqStr("Local endpoint: an interface such as `wan`, or a virtual IP."),
			"remote_address":        reqStr("Peer address where encapsulated gif packets will be sent."),
			"tunnel_local_address":  reqStr("Local gif tunnel endpoint."),
			"tunnel_remote_address": reqStr("Remote gif tunnel endpoint."),
			"tunnel_remote_net":     tunnelRemoteNet(),
			"description":           optStr(descrHelp, ""),
			"ecn_friendly":          optBool("ECN friendly behavior (the `link1` flag). Note that the ECN friendly behavior violates RFC2893. This should be used in mutual agreement with the peer.", false),
			"ingress_filtering":     optBool("Ingress filtering on outer tunnel source (cleared by the `link2` flag). Ingress filtering on outer tunnel source can break tunnel operation in asymmetrically routed networks, in which case this can be disabled by setting this to `false`.", true),
			"ipv6_mtu_clamp": schema.BoolAttribute{
				MarkdownDescription: "Clamp the effective MTU to 1280 bytes when the outer tunnel protocol is IPv6. Setting `false` is the UI's \"Disable IPv6 MTU clamping\" and requires OPNsense 26.7 or later; leave unset on older versions. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"device": computedStr("Device name assigned by OPNsense, e.g. `gif0`."),
			"id":     computedStr("UUID of the tunnel."),
		},
	}
}

func convertGifSchemaToStruct(d *gifResourceModel) (*interfaces.Gif, error) {
	noClamp := "" // omitted, so OPNsense before 26.7 never sees it
	if !d.Ipv6MtuClamp.IsNull() && !d.Ipv6MtuClamp.IsUnknown() {
		noClamp = tools.BoolToString(!d.Ipv6MtuClamp.ValueBool())
	}
	return &interfaces.Gif{
		LocalAddress:        d.LocalAddress.ValueString(),
		RemoteAddress:       d.RemoteAddress.ValueString(),
		TunnelLocalAddress:  d.TunnelLocalAddress.ValueString(),
		TunnelRemoteAddress: d.TunnelRemoteAddress.ValueString(),
		TunnelRemoteNet:     tools.Int64ToString(d.TunnelRemoteNet.ValueInt64()),
		Description:         d.Description.ValueString(),
		Link1:               tools.BoolToString(d.EcnFriendly.ValueBool()),
		Link2:               tools.BoolToString(!d.IngressFiltering.ValueBool()),
		NoClamp:             noClamp,
	}, nil
}

func convertGifStructToSchema(d *interfaces.Gif) (*gifResourceModel, error) {
	return &gifResourceModel{
		LocalAddress:        types.StringValue(d.LocalAddress),
		RemoteAddress:       types.StringValue(d.RemoteAddress),
		TunnelLocalAddress:  types.StringValue(d.TunnelLocalAddress),
		TunnelRemoteAddress: types.StringValue(d.TunnelRemoteAddress),
		TunnelRemoteNet:     tools.StringToInt64Null(d.TunnelRemoteNet),
		Description:         types.StringValue(d.Description),
		EcnFriendly:         types.BoolValue(tools.StringToBool(d.Link1)),
		IngressFiltering:    types.BoolValue(!tools.StringToBool(d.Link2)),
		Ipv6MtuClamp:        types.BoolValue(!tools.StringToBool(d.NoClamp)),
		Device:              types.StringValue(d.Device),
	}, nil
}

func mergeGifWriteOnly(prior, read *gifResourceModel) {}
