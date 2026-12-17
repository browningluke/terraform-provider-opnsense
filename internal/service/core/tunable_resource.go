package core

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/core"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// tunableDefinition is opnsense_system_tunable.
var tunableDefinition = generic.Definition[core.Tunable, tunableResourceModel]{
	ServiceName: "system",
	TypeName:    "tunable",

	ResourceSchema:   tunableResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(tunableResourceSchema(), "id"),

	FromModel: convertTunableSchemaToStruct,
	ToModel:   convertTunableStructToSchema,

	GetID: func(m *tunableResourceModel) types.String { return m.Id },
	SetID: func(m *tunableResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, t *core.Tunable) (string, error) {
		return c.Core().AddTunable(ctx, t)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*core.Tunable, error) {
		return c.Core().GetTunable(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, t *core.Tunable) error {
		return c.Core().UpdateTunable(ctx, id, t)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Core().DeleteTunable(ctx, id)
	},
}
