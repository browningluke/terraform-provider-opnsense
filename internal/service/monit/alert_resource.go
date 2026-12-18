package monit

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/monit"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// alertDefinition is opnsense_monit_alert.
var alertDefinition = generic.Definition[monit.Alert, alertResourceModel]{
	ServiceName: "monit",
	TypeName:    "alert",

	ResourceSchema:   alertResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(alertResourceSchema(), "id"),

	FromModel: convertAlertSchemaToStruct,
	ToModel:   convertAlertStructToSchema,

	GetID: func(m *alertResourceModel) types.String { return m.Id },
	SetID: func(m *alertResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *monit.Alert) (string, error) {
		return c.Monit().AddAlert(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*monit.Alert, error) {
		return c.Monit().GetAlert(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *monit.Alert) error {
		return c.Monit().UpdateAlert(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Monit().DeleteAlert(ctx, id)
	},
}
