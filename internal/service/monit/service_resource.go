package monit

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/monit"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// serviceDefinition is opnsense_monit_service.
var serviceDefinition = generic.Definition[monit.Service, serviceResourceModel]{
	ServiceName: "monit",
	TypeName:    "service",

	ResourceSchema:   serviceResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(serviceResourceSchema(), "id"),

	FromModel: convertServiceSchemaToStruct,
	ToModel:   convertServiceStructToSchema,

	GetID: func(m *serviceResourceModel) types.String { return m.Id },
	SetID: func(m *serviceResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *monit.Service) (string, error) {
		return c.Monit().AddService(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*monit.Service, error) {
		return c.Monit().GetService(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *monit.Service) error {
		return c.Monit().UpdateService(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Monit().DeleteService(ctx, id)
	},
}
