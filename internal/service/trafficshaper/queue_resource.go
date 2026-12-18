package trafficshaper

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/trafficshaper"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// queueDefinition is opnsense_trafficshaper_queue.
var queueDefinition = generic.Definition[trafficshaper.Queue, queueResourceModel]{
	ServiceName: "trafficshaper",
	TypeName:    "queue",

	ResourceSchema:   queueResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(queueResourceSchema(), "id"),

	FromModel: convertQueueSchemaToStruct,
	ToModel:   convertQueueStructToSchema,

	GetID: func(m *queueResourceModel) types.String { return m.Id },
	SetID: func(m *queueResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *trafficshaper.Queue) (string, error) {
		return c.Trafficshaper().AddQueue(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*trafficshaper.Queue, error) {
		return c.Trafficshaper().GetQueue(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *trafficshaper.Queue) error {
		return c.Trafficshaper().UpdateQueue(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Trafficshaper().DeleteQueue(ctx, id)
	},
}
