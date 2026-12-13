package firewall

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/firewall"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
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
		Version: 1,

		Attributes: map[string]schema.Attribute{
			"mode": schema.StringAttribute{
				MarkdownDescription: "How source NAT rules are handled: `automatic` generates rules, `hybrid` combines manual and automatic rules, `advanced` (manual) only uses configured rules, and `disabled` turns source NAT off. Defaults to `\"automatic\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("automatic"),
				Validators:          []validator.String{stringvalidator.OneOf("automatic", "hybrid", "advanced", "disabled")},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Fixed identifier of the singleton, always `" + sourceNatSettingsID + "`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func sourceNatSettingsDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "Read the source NAT (outbound NAT) mode.",

		Attributes: map[string]dschema.Attribute{
			"mode": dschema.StringAttribute{
				MarkdownDescription: "How source NAT rules are handled: `automatic`, `hybrid`, `advanced` (manual) or `disabled`.",
				Computed:            true,
			},
			"id": dschema.StringAttribute{
				MarkdownDescription: "Fixed identifier, always `" + sourceNatSettingsID + "`.",
				Computed:            true,
			},
		},
	}
}

func convertSourceNatSettingsSchemaToStruct(d *sourceNatSettingsResourceModel) *firewall.SourceNatFilter {
	return &firewall.SourceNatFilter{
		General: firewall.SourceNatGeneral{SnatMode: api.SelectedMap(d.Mode.ValueString())},
	}
}

func convertSourceNatSettingsStructToSchema(d *firewall.SourceNatFilter) *sourceNatSettingsResourceModel {
	mode := d.General.SnatMode.String()
	if mode == "" {
		mode = "automatic"
	}
	return &sourceNatSettingsResourceModel{
		Mode: types.StringValue(mode),
		Id:   types.StringValue(sourceNatSettingsID),
	}
}
