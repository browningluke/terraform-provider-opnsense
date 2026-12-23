package core

import (
	"github.com/browningluke/opnsense-go/pkg/core"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const firmwareSettingsID = "firmware_settings"

type firmwareSettingsResourceModel struct {
	Mirror       types.String `tfsdk:"mirror"`
	Flavour      types.String `tfsdk:"flavour"`
	Type         types.String `tfsdk:"type"`
	Subscription types.String `tfsdk:"subscription"`
	Reboot       types.Bool   `tfsdk:"reboot"`
	Aux          types.Bool   `tfsdk:"aux"`

	Id types.String `tfsdk:"id"`
}

func firmwareSettingsResourceSchema() schema.Schema {
	// Every setting is optional: leave one unset and the firewall's value is kept.
	str := func(desc string) schema.StringAttribute {
		return schema.StringAttribute{
			MarkdownDescription: desc,
			Optional:            true,
			Computed:            true,
			PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		}
	}
	boolean := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{
			MarkdownDescription: desc,
			Optional:            true,
			Computed:            true,
			PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
		}
	}
	subscription := str("Provide subscription key. Only accepted together with a subscription (Deciso) mirror or a custom mirror URL.")
	subscription.Sensitive = true

	return schema.Schema{
		MarkdownDescription: "Firmware settings (System > Firmware > Settings): the package mirror, flavour and release type. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + firmwareSettingsID + "\"`); " +
			"destroying it only removes it from state. Unset attributes keep the firewall's value. " +
			"In order to apply these settings a firmware update must be performed after save, which can include a reboot of the system. " +
			"Installed plugins are not part of this resource.",
		Version: 1,

		Attributes: map[string]schema.Attribute{
			"mirror":       str("Select an alternate firmware mirror: a mirror URL, or `\"\"` for the default mirror."),
			"flavour":      str("Select an alternate firmware flavour, or `\"\"` for the default flavour."),
			"type":         str("Select the release type: `\"\"` (Community), `devel` (Development) or `business` (Business, requires a subscription)."),
			"subscription": subscription,
			"reboot":       boolean("When enabled, always reboot after a successful update."),
			"aux":          boolean("When enabled, activate the auxiliary packages repository."),
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + firmwareSettingsID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertFirmwareSettingsSchemaToStruct(d *firmwareSettingsResourceModel) *core.FirmwareSettings {
	return &core.FirmwareSettings{
		Mirror:       d.Mirror.ValueString(),
		Flavour:      d.Flavour.ValueString(),
		Type:         d.Type.ValueString(),
		Subscription: d.Subscription.ValueString(),
		Reboot:       tools.BoolToString(d.Reboot.ValueBool()),
		Aux:          tools.BoolToString(d.Aux.ValueBool()),
	}
}

func convertFirmwareSettingsStructToSchema(d *core.FirmwareSettings) *firmwareSettingsResourceModel {
	return &firmwareSettingsResourceModel{
		Mirror:       types.StringValue(d.Mirror),
		Flavour:      types.StringValue(d.Flavour),
		Type:         types.StringValue(d.Type),
		Subscription: types.StringValue(d.Subscription),
		Reboot:       types.BoolValue(tools.StringToBool(d.Reboot)),
		Aux:          types.BoolValue(tools.StringToBool(d.Aux)),
		Id:           types.StringValue(firmwareSettingsID),
	}
}
