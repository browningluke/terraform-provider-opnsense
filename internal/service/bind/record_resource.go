package bind

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/bind"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// recordDefinition is opnsense_bind_record.
var recordDefinition = generic.Definition[bind.Record, recordResourceModel]{
	ServiceName: "bind",
	TypeName:    "record",

	ResourceSchema:   recordResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(recordResourceSchema(), "id"),

	FromModel: convertRecordSchemaToStruct,
	ToModel:   convertRecordStructToSchema,

	GetID: func(m *recordResourceModel) types.String { return m.Id },
	SetID: func(m *recordResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *bind.Record) (string, error) {
		return c.Bind().AddRecord(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*bind.Record, error) {
		return c.Bind().GetRecord(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *bind.Record) error {
		return c.Bind().UpdateRecord(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Bind().DeleteRecord(ctx, id)
	},
}
