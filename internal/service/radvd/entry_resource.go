package radvd

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/radvd"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// entryDefinition is opnsense_radvd_entry. The client's CRUD calls apply the
// change with radvd/service/reconfigure.
var entryDefinition = generic.Definition[radvd.Entry, entryResourceModel]{
	ServiceName: "radvd",
	TypeName:    "entry",

	ResourceSchema:   entryResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(entryResourceSchema(), "id"),

	FromModel: convertEntrySchemaToStruct,
	ToModel:   convertEntryStructToSchema,

	GetID: func(m *entryResourceModel) types.String { return m.Id },
	SetID: func(m *entryResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, e *radvd.Entry) (string, error) {
		return c.Radvd().AddEntry(ctx, e)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*radvd.Entry, error) {
		return c.Radvd().GetEntry(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, e *radvd.Entry) error {
		return c.Radvd().UpdateEntry(ctx, id, e)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Radvd().DeleteEntry(ctx, id)
	},
}
