package caddy

import (
	"github.com/browningluke/opnsense-go/pkg/caddy"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type openvpnStaticKeyResourceModel struct {
	StaticKey   types.String `tfsdk:"static_key"`
	Description types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func openvpnStaticKeyResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "An OpenVPN static key that layer4 routes match on (Services > Caddy Web Server > Layer4 Proxy > OpenVPN Static Keys). Requires the `os-caddy` plugin.",
		Attributes: map[string]schema.Attribute{
			"static_key":  schema.StringAttribute{MarkdownDescription: "Paste an OpenVPN Static key.", Required: true, Sensitive: true},
			"description": schema.StringAttribute{MarkdownDescription: "Description.", Required: true},
			"id":          schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the openvpn static key.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertOpenvpnStaticKeySchemaToStruct(d *openvpnStaticKeyResourceModel) (*caddy.Layer4Openvpn, error) {
	return &caddy.Layer4Openvpn{
		StaticKey:   d.StaticKey.ValueString(),
		Description: d.Description.ValueString(),
	}, nil
}

func convertOpenvpnStaticKeyStructToSchema(d *caddy.Layer4Openvpn) (*openvpnStaticKeyResourceModel, error) {
	return &openvpnStaticKeyResourceModel{
		StaticKey:   types.StringValue(d.StaticKey),
		Description: types.StringValue(d.Description),
	}, nil
}
