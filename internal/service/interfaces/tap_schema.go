package interfaces

import (
	"github.com/browningluke/opnsense-go/pkg/interfaces"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type tapResourceModel struct {
	Description types.String `tfsdk:"description"`
	Device      types.String `tfsdk:"device"`

	Id types.String `tfsdk:"id"`
}

func tapResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "TAP interfaces (Interfaces > Devices > TAP): virtual Ethernet devices, e.g. as a bridge member. " +
			"Assign the device with `opnsense_interfaces_assignment` to give it an address. Requires OPNsense 26.7.9 or later.",
		Attributes: map[string]schema.Attribute{
			"description": reqStr("Description."),
			"device":      computedStr("Device name assigned by OPNsense, e.g. `tap01`."),
			"id":          computedStr("UUID of the TAP interface."),
		},
	}
}

func convertTapSchemaToStruct(d *tapResourceModel) (*interfaces.Tap, error) {
	return &interfaces.Tap{Description: d.Description.ValueString()}, nil
}

func convertTapStructToSchema(d *interfaces.Tap) (*tapResourceModel, error) {
	return &tapResourceModel{
		Description: types.StringValue(d.Description),
		Device:      types.StringValue(d.DeviceName),
	}, nil
}
