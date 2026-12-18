package monit

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/monit"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// testDefinition is opnsense_monit_test.
var testDefinition = generic.Definition[monit.Test, testResourceModel]{
	ServiceName: "monit",
	TypeName:    "test",

	ResourceSchema:   testResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(testResourceSchema(), "id"),

	FromModel: convertTestSchemaToStruct,
	ToModel:   convertTestStructToSchema,

	GetID: func(m *testResourceModel) types.String { return m.Id },
	SetID: func(m *testResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *monit.Test) (string, error) {
		return c.Monit().AddTest(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*monit.Test, error) {
		return c.Monit().GetTest(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *monit.Test) error {
		return c.Monit().UpdateTest(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Monit().DeleteTest(ctx, id)
	},
}
