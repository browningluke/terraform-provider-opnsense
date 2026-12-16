package syslog

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/syslog"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// destinationDefinition is everything specific to opnsense_syslog_destination:
// its schemas, conversions and API calls. The generic package supplies the
// Terraform lifecycle for both the resource and the data source.
var destinationDefinition = generic.Definition[syslog.Destination, destinationResourceModel]{
	ServiceName: "syslog",
	TypeName:    "destination",

	ResourceSchema:   destinationResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(destinationResourceSchema(), "id"),

	FromModel:      convertDestinationSchemaToStruct,
	ToModel:        convertDestinationStructToSchema,
	MergeWriteOnly: mergeDestinationWriteOnly,

	GetID: func(m *destinationResourceModel) types.String { return m.Id },
	SetID: func(m *destinationResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, d *syslog.Destination) (string, error) {
		return c.Syslog().AddDestination(ctx, d)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*syslog.Destination, error) {
		return c.Syslog().GetDestination(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, d *syslog.Destination) error {
		return c.Syslog().UpdateDestination(ctx, id, d)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Syslog().DeleteDestination(ctx, id)
	},
}
