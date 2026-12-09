package core

import (
	"github.com/browningluke/opnsense-go/pkg/core"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type tunableResourceModel struct {
	Tunable      types.String `tfsdk:"tunable"`
	Value        types.String `tfsdk:"value"`
	Description  types.String `tfsdk:"description"`
	DefaultValue types.String `tfsdk:"default_value"`
	Type         types.String `tfsdk:"type"`

	Id types.String `tfsdk:"id"`
}

func tunableResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "System tunables: sysctl values and boot-time loader settings (System > Settings > Tunables). " +
			"OPNsense ships many tunables already; import an existing one by UUID instead of creating a duplicate. " +
			"Destroying a tunable removes it from the configuration but does not reset the running value until reboot.",

		Attributes: map[string]schema.Attribute{
			"tunable": schema.StringAttribute{
				MarkdownDescription: "Tunable name, e.g. `net.inet.tcp.blackhole`.",
				Required:            true,
			},
			"value": schema.StringAttribute{
				MarkdownDescription: "Value to set. Empty uses the default value. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Description. When unset, OPNsense fills in the kernel's description of the sysctl on create, and later applies keep the current description.",
				Optional:            true,
				Computed:            true,
				// OPNsense replaces an empty description with the sysctl's own description.
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"default_value": schema.StringAttribute{
				MarkdownDescription: "The system default for this tunable, if OPNsense knows it.",
				Computed:            true,
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "Tunable type as shown in the UI: `w` runtime, `t` boot-time, `y` read-only; empty is shown as environment.",
				Computed:            true,
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the tunable.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertTunableSchemaToStruct(d *tunableResourceModel) (*core.Tunable, error) {
	return &core.Tunable{
		Tunable:     d.Tunable.ValueString(),
		Value:       d.Value.ValueString(),
		Description: d.Description.ValueString(),
	}, nil
}

func convertTunableStructToSchema(d *core.Tunable) (*tunableResourceModel, error) {
	return &tunableResourceModel{
		Tunable:      types.StringValue(d.Tunable),
		Value:        types.StringValue(d.Value),
		Description:  types.StringValue(d.Description),
		DefaultValue: types.StringValue(d.DefaultValue),
		Type:         types.StringValue(d.Type),
	}, nil
}

func mergeTunableWriteOnly(prior, read *tunableResourceModel) {}
