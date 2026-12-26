package ids

import (
	"github.com/browningluke/opnsense-go/pkg/ids"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type rulesetResourceModel struct {
	Filename         types.String `tfsdk:"filename"`
	Enabled          types.Bool   `tfsdk:"enabled"`
	Description      types.String `tfsdk:"description"`
	DocumentationURL types.String `tfsdk:"documentation_url"`

	Id types.String `tfsdk:"id"`
}

func rulesetResourceSchema() schema.Schema {
	computed := func(desc string) schema.StringAttribute {
		return schema.StringAttribute{MarkdownDescription: desc, Computed: true,
			PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}
	}
	return schema.Schema{
		MarkdownDescription: "Enable an intrusion detection ruleset (Services > Intrusion Detection > Administration > Download). " +
			"The rulesets OPNsense can download ship with it and are identified by file name, so this resource only switches one on or off; " +
			"destroying it disables the ruleset, OPNsense's default, even if it was enabled before. " +
			"Enabling does not download the rules: the rule update job (or Download & Update Rules in the web UI) fetches them. " +
			"Applying runs the IDS reconfigure, like the web UI's Apply button.",
		Attributes: map[string]schema.Attribute{
			"filename": schema.StringAttribute{
				MarkdownDescription: "File name of the ruleset, e.g. `abuse.ch.feodotracker.rules`, as listed under Download.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable ruleset. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"description":       computed("Description of the ruleset."),
			"documentation_url": computed("Source (documentation link) of the ruleset."),
			"id":                computed("File name of the ruleset."),
		},
	}
}

func convertRulesetSchemaToStruct(d *rulesetResourceModel) (*ids.Ruleset, error) {
	return &ids.Ruleset{
		Filename: d.Filename.ValueString(),
		Enabled:  tools.BoolToString(d.Enabled.ValueBool()),
	}, nil
}

func convertRulesetStructToSchema(d *ids.Ruleset) (*rulesetResourceModel, error) {
	return &rulesetResourceModel{
		Filename:         types.StringValue(d.Filename),
		Enabled:          types.BoolValue(tools.StringToBool(d.Enabled)),
		Description:      types.StringValue(d.Description),
		DocumentationURL: types.StringValue(d.DocumentationURL),
	}, nil
}
