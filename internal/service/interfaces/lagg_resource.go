package interfaces

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/interfaces"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// laggDefinition is opnsense_interfaces_lagg. The client applies each write
// with interfaces/lagg_settings/reconfigure.
var laggDefinition = generic.Definition[interfaces.Lagg, laggResourceModel]{
	ServiceName: "interfaces",
	TypeName:    "lagg",

	ResourceSchema:   laggResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(laggResourceSchema(), "id"),

	FromModel: convertLaggSchemaToStruct,
	ToModel:   convertLaggStructToSchema,

	GetID: func(m *laggResourceModel) types.String { return m.Id },
	SetID: func(m *laggResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, l *interfaces.Lagg) (string, error) {
		return c.Interfaces().AddLagg(ctx, l)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*interfaces.Lagg, error) {
		return c.Interfaces().GetLagg(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, l *interfaces.Lagg) error {
		return c.Interfaces().UpdateLagg(ctx, id, l)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Interfaces().DeleteLagg(ctx, id)
	},
}
