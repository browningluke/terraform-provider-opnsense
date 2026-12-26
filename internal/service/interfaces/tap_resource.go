package interfaces

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/interfaces"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// tapDefinition is opnsense_interfaces_tap. The client applies each write
// with interfaces/tap_settings/reconfigure.
var tapDefinition = generic.Definition[interfaces.Tap, tapResourceModel]{
	ServiceName: "interfaces",
	TypeName:    "tap",

	ResourceSchema:   tapResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(tapResourceSchema(), "id"),

	FromModel: convertTapSchemaToStruct,
	ToModel:   convertTapStructToSchema,

	GetID: func(m *tapResourceModel) types.String { return m.Id },
	SetID: func(m *tapResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, t *interfaces.Tap) (string, error) {
		return c.Interfaces().AddTap(ctx, t)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*interfaces.Tap, error) {
		return c.Interfaces().GetTap(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, t *interfaces.Tap) error {
		return c.Interfaces().UpdateTap(ctx, id, t)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Interfaces().DeleteTap(ctx, id)
	},
}
