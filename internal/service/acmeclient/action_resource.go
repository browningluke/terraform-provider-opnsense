package acmeclient

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/acmeclient"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// actionDefinition is opnsense_acmeclient_action.
var actionDefinition = generic.Definition[acmeclient.Action, actionResourceModel]{
	ServiceName: "acmeclient",
	TypeName:    "action",

	ResourceSchema:   actionResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(actionResourceSchema(), "id"),

	FromModel: convertActionSchemaToStruct,
	ToModel:   convertActionStructToSchema,

	GetID: func(m *actionResourceModel) types.String { return m.Id },
	SetID: func(m *actionResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *acmeclient.Action) (string, error) {
		return c.Acmeclient().AddAction(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*acmeclient.Action, error) {
		return c.Acmeclient().GetAction(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *acmeclient.Action) error {
		return c.Acmeclient().UpdateAction(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Acmeclient().DeleteAction(ctx, id)
	},
}
