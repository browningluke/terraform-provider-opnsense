package diagnostics

import (
	"context"
	"regexp"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/diagnostics"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type logTemplateResourceModel struct {
	Name     types.String `tfsdk:"name"`
	MatchAny types.Bool   `tfsdk:"match_any"`
	Filters  types.Set    `tfsdk:"filters"`
	Id       types.String `tfsdk:"id"`
}

func logTemplateResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Saved filter template of the firewall log live view (Firewall > Log Files > Live View, Templates). " +
			"Selecting a template in the live view applies its filters.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				MarkdownDescription: "Template name shown in the live view's template list.",
				Required:            true,
				Validators:          []validator.String{stringvalidator.LengthBetween(1, 255)},
			},
			"match_any": schema.BoolAttribute{
				MarkdownDescription: "Select any of given criteria (or). When `false`, a log entry must match every filter. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"filters": schema.SetAttribute{
				MarkdownDescription: "Filters in the live view's `<field><operator><value>` form, e.g. `action=block` or `dstport!=443`. " +
					"Operators: `~` (contains), `=` (is), `!~` (does not contain), `!=` (is not). " +
					"Fields: `action`, `interface` (value is the device name, e.g. `vtnet0`), `dir`, `__timestamp__`, `src`, `srchostname`, `srcport`, " +
					"`dst`, `dsthostname`, `dstport`, `protoname`, `label`, `rid` (rule ID), `tcpflags`. " +
					"Match either address or port with `src or dst` and `srcport or dstport`. A filter can't contain a comma.",
				Required:    true,
				ElementType: types.StringType,
				Validators: []validator.Set{
					setvalidator.SizeAtLeast(1),
					setvalidator.ValueStringsAre(
						stringvalidator.LengthAtMost(255),
						// OPNsense stores the filters comma-separated and the live view splits each on its operator.
						stringvalidator.RegexMatches(regexp.MustCompile(`^[^,]+[=~][^,]*$`), "must be <field><operator><value> without a comma"),
					),
				},
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the template.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

// logTemplateDefinition is opnsense_firewall_log_template. The API lives under
// diagnostics/lvtemplate, but users know it from the firewall log page.
var logTemplateDefinition = generic.Definition[diagnostics.LiveViewTemplate, logTemplateResourceModel]{
	ServiceName: "firewall",
	TypeName:    "log_template",

	ResourceSchema:   logTemplateResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(logTemplateResourceSchema(), "id"),

	FromModel: func(m *logTemplateResourceModel) (*diagnostics.LiveViewTemplate, error) {
		return &diagnostics.LiveViewTemplate{
			Name:    m.Name.ValueString(),
			Or:      tools.BoolToString(m.MatchAny.ValueBool()),
			Filters: api.SelectedMapList(tools.SetToStringSlice(m.Filters)),
		}, nil
	},
	ToModel: func(t *diagnostics.LiveViewTemplate) (*logTemplateResourceModel, error) {
		return &logTemplateResourceModel{
			Name:     types.StringValue(t.Name),
			MatchAny: types.BoolValue(tools.StringToBool(t.Or)),
			Filters:  tools.StringSliceToSet(t.Filters),
		}, nil
	},

	GetID: func(m *logTemplateResourceModel) types.String { return m.Id },
	SetID: func(m *logTemplateResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, t *diagnostics.LiveViewTemplate) (string, error) {
		return c.Diagnostics().AddLiveViewTemplate(ctx, t)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*diagnostics.LiveViewTemplate, error) {
		return c.Diagnostics().GetLiveViewTemplate(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, t *diagnostics.LiveViewTemplate) error {
		return c.Diagnostics().UpdateLiveViewTemplate(ctx, id, t)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Diagnostics().DeleteLiveViewTemplate(ctx, id)
	},
}
