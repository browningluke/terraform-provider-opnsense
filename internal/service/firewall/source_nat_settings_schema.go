package firewall

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/firewall"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// sourceNatSettingsID is the fixed ID of the opnsense_firewall_source_nat_settings singleton.
const sourceNatSettingsID = "firewall_source_nat_settings"

// sourceNatSettingsResourceModel describes the resource data model.
type sourceNatSettingsResourceModel struct {
	Mode types.String `tfsdk:"mode"`

	Id types.String `tfsdk:"id"`
}

func sourceNatSettingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Configure the source NAT (outbound NAT) mode (Firewall > NAT > Source NAT). Manual rules are managed with `opnsense_firewall_nat`.\n\n" +
			"This is a singleton resource: it cannot be created or destroyed, only imported and updated. Import it with the ID `" + sourceNatSettingsID + "`. Removing it from the configuration only removes it from state.",
		// Version 1 matches state written by earlier builds of this resource.
		Version: 1,

		Attributes: map[string]schema.Attribute{
			"mode": schema.StringAttribute{
				MarkdownDescription: "Choose how source NAT rules are handled. Automatic mode (`automatic`) generates rules for you, hybrid mode (`hybrid`) combines manual and automatic rules, manual mode (`advanced`) only uses configured rules, and disabled mode (`disabled`) turns source NAT off. When unset, Terraform keeps the value configured in OPNsense.",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.String{stringvalidator.OneOf("automatic", "hybrid", "advanced", "disabled")},
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Fixed identifier of the singleton, always `" + sourceNatSettingsID + "`.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertSourceNatSettingsSchemaToStruct(d *sourceNatSettingsResourceModel) (*firewall.SourceNatGeneral, error) {
	return &firewall.SourceNatGeneral{SnatMode: api.SelectedMap(d.Mode.ValueString())}, nil
}

func convertSourceNatSettingsStructToSchema(d *firewall.SourceNatGeneral) (*sourceNatSettingsResourceModel, error) {
	return &sourceNatSettingsResourceModel{
		Mode: types.StringValue(d.SnatMode.String()),
		Id:   types.StringValue(sourceNatSettingsID),
	}, nil
}
