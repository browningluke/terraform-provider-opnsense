package ids

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/ids"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type policyResourceModel struct {
	Enabled     types.Bool   `tfsdk:"enabled"`
	Priority    types.Int64  `tfsdk:"priority"`
	Rulesets    types.Set    `tfsdk:"rulesets"`
	Actions     types.Set    `tfsdk:"actions"`
	Content     types.Set    `tfsdk:"content"`
	NewAction   types.String `tfsdk:"new_action"`
	Description types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func policyResourceSchema() schema.Schema {
	set := func(desc string, validators ...validator.Set) schema.SetAttribute {
		return schema.SetAttribute{MarkdownDescription: desc + " Defaults to `[]`.", ElementType: types.StringType,
			Optional: true, Computed: true, Default: setdefault.StaticValue(tools.EmptySetValue(types.StringType)), Validators: validators}
	}
	return schema.Schema{
		MarkdownDescription: "Intrusion detection rule policy (Services > Intrusion Detection > Policy). A policy changes the action of the installed rules " +
			"it matches by ruleset, configured action and rule metadata; an empty filter matches every rule. " +
			"Applying runs the IDS reconfigure, like the web UI's Apply button.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable this policy. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"priority": schema.Int64Attribute{
				MarkdownDescription: "Policies are processed on a first match basis a lower number means more important. Defaults to `0`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(0),
				Validators:          []validator.Int64{int64validator.AtLeast(0)},
			},
			"rulesets": set("Rulesets this policy applies to (all when none selected), by file name. A ruleset must be enabled first, "+
				"e.g. `[opnsense_ids_ruleset.example.filename]`.",
				setvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(1))),
			"actions": set("Rule configured action: only rules whose action is one of `disable`, `alert`, `drop` match (all when none selected).",
				setvalidator.ValueStringsAre(stringvalidator.OneOf("disable", "alert", "drop"))),
			"content": set("Metadata rules per category, as `<property>.<value>` (e.g. `signature_severity.Major`). " +
				"OPNsense only accepts values from the metadata of rules already downloaded."),
			"new_action": schema.StringAttribute{
				MarkdownDescription: "Action to perform when filter policy applies. One of `default` (keep the rule's action), `alert`, `drop`, `disable`. " +
					"Defaults to `alert`.",
				Optional:   true,
				Computed:   true,
				Default:    stringdefault.StaticString("alert"),
				Validators: []validator.String{stringvalidator.OneOf("default", "alert", "drop", "disable")},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Description of the policy. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the policy.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertPolicySchemaToStruct(d *policyResourceModel) (*ids.Policy, error) {
	return &ids.Policy{
		Enabled:     tools.BoolToString(d.Enabled.ValueBool()),
		Priority:    tools.Int64ToString(d.Priority.ValueInt64()),
		Rulesets:    api.SelectedMapList(tools.SetToStringSlice(d.Rulesets)),
		Action:      api.SelectedMapList(tools.SetToStringSlice(d.Actions)),
		Content:     api.SelectedMapList(tools.SetToStringSlice(d.Content)),
		NewAction:   api.SelectedMap(d.NewAction.ValueString()),
		Description: d.Description.ValueString(),
	}, nil
}

func convertPolicyStructToSchema(d *ids.Policy) (*policyResourceModel, error) {
	return &policyResourceModel{
		Enabled:     types.BoolValue(tools.StringToBool(d.Enabled)),
		Priority:    types.Int64Value(tools.StringToInt64(d.Priority)),
		Rulesets:    tools.StringSliceToSet(d.Rulesets),
		Actions:     tools.StringSliceToSet(d.Action),
		Content:     tools.StringSliceToSet(d.Content),
		NewAction:   types.StringValue(d.NewAction.String()),
		Description: types.StringValue(d.Description),
	}, nil
}
