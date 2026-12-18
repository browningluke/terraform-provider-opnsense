package haproxy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/haproxy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// frontendDefinition is opnsense_haproxy_frontend. There is no data source.
var frontendDefinition = generic.Definition[haproxy.Frontend, frontendResourceModel]{
	ServiceName: "haproxy",
	TypeName:    "frontend",

	ResourceSchema: frontendResourceSchema(),

	FromModel: convertFrontendSchemaToStruct,
	ToModel:   convertFrontendStructToSchema,

	GetID: func(m *frontendResourceModel) types.String { return m.Id },
	SetID: func(m *frontendResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *haproxy.Frontend) (string, error) {
		return c.Haproxy().AddFrontend(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*haproxy.Frontend, error) {
		return c.Haproxy().GetFrontend(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *haproxy.Frontend) error {
		return c.Haproxy().UpdateFrontend(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Haproxy().DeleteFrontend(ctx, id)
	},
}
