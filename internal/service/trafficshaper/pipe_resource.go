package trafficshaper

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/trafficshaper"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// pipeDefinition is opnsense_trafficshaper_pipe.
var pipeDefinition = generic.Definition[trafficshaper.Pipe, pipeResourceModel]{
	ServiceName: "trafficshaper",
	TypeName:    "pipe",

	ResourceSchema:   pipeResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(pipeResourceSchema(), "id"),

	FromModel: convertPipeSchemaToStruct,
	ToModel:   convertPipeStructToSchema,

	GetID: func(m *pipeResourceModel) types.String { return m.Id },
	SetID: func(m *pipeResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *trafficshaper.Pipe) (string, error) {
		return c.Trafficshaper().AddPipe(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*trafficshaper.Pipe, error) {
		return c.Trafficshaper().GetPipe(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *trafficshaper.Pipe) error {
		return c.Trafficshaper().UpdatePipe(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Trafficshaper().DeletePipe(ctx, id)
	},
}
