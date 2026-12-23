package hwprobe

import (
	"github.com/browningluke/opnsense-go/pkg/hwprobe"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "hwprobe_settings"

type settingsResourceModel struct {
	Enabled types.Bool `tfsdk:"enabled"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "HW-Probe settings (Services > HWProbe). Requires the `os-hw-probe` plugin. " +
			"The plugin stores this flag, but in os-hw-probe 1.0 nothing reads it and the GUI page has no field for it: reports are only generated and uploaded on demand from that page. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + settingsID + "\"`); " +
			"destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{MarkdownDescription: "Enable HW-Probe. Unset keeps the current value.", Optional: true, Computed: true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}},
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + settingsID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*hwprobe.General, error) {
	return &hwprobe.General{Enabled: tools.BoolToString(d.Enabled.ValueBool())}, nil
}

func convertSettingsStructToSchema(d *hwprobe.General) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		Enabled: types.BoolValue(tools.StringToBool(d.Enabled)),
		Id:      types.StringValue(settingsID),
	}, nil
}
