package diagnostics

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/diagnostics"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const systemHealthID = "diagnostics_systemhealth"

type systemHealthResourceModel struct {
	Enabled types.Bool   `tfsdk:"enabled"`
	Id      types.String `tfsdk:"id"`
}

func systemHealthResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "System health settings (Reporting > Settings). Requires OPNsense 26.7 or later. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + systemHealthID + "\"`); " +
			"destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enables the RRD graphing backend. Note that if disabled, existing RRD data is not deleted. " +
					"When enabled, starts a cron job that runs every minute, collecting helpful system metrics to be shown in the graph on the \"health\" tab. " +
					"Unset keeps the current value.",
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + systemHealthID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

// systemHealthDefinition is opnsense_diagnostics_systemhealth, a singleton: the
// generic package turns create into an import hint and delete into a state-only removal.
var systemHealthDefinition = generic.Definition[diagnostics.SystemHealth, systemHealthResourceModel]{
	ServiceName: "diagnostics",
	TypeName:    "systemhealth",

	ResourceSchema:   systemHealthResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(systemHealthResourceSchema()),

	FromModel: func(m *systemHealthResourceModel) (*diagnostics.SystemHealth, error) {
		return &diagnostics.SystemHealth{Enabled: tools.BoolToString(m.Enabled.ValueBool())}, nil
	},
	ToModel: func(s *diagnostics.SystemHealth) (*systemHealthResourceModel, error) {
		return &systemHealthResourceModel{
			Enabled: types.BoolValue(tools.StringToBool(s.Enabled)),
			Id:      types.StringValue(systemHealthID),
		}, nil
	},

	GetID: func(*systemHealthResourceModel) types.String { return types.StringValue(systemHealthID) },
	SetID: func(m *systemHealthResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*diagnostics.SystemHealth, error) {
		result, err := c.Diagnostics().SystemHealthGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.SystemHealth, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *diagnostics.SystemHealth) error {
		res, err := c.Diagnostics().SystemHealthSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the system health settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Diagnostics().Client().ReconfigureService(ctx, "/diagnostics/systemhealth/reconfigure")
	},
}
