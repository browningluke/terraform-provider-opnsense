package cron

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/cron"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// jobDefinition is everything specific to opnsense_cron_job: its schemas,
// conversions and API calls. The generic package supplies the Terraform
// lifecycle for both the resource and the data source.
var jobDefinition = generic.Definition[cron.Job, jobResourceModel]{
	ServiceName: "cron",
	TypeName:    "job",

	ResourceSchema:   jobResourceSchema(),
	DataSourceSchema: jobDataSourceSchema(),

	FromModel: convertJobSchemaToStruct,
	ToModel:   convertJobStructToSchema,

	GetID: func(m *jobResourceModel) types.String { return m.Id },
	SetID: func(m *jobResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, job *cron.Job) (string, error) {
		return c.Cron().AddJob(ctx, job)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*cron.Job, error) {
		return c.Cron().GetJob(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, job *cron.Job) error {
		return c.Cron().UpdateJob(ctx, id, job)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Cron().DeleteJob(ctx, id)
	},
}
