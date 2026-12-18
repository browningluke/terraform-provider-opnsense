package haproxy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/haproxy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// backendDefinition is opnsense_haproxy_backend. There is no data source.
var backendDefinition = generic.Definition[haproxy.Backend, backendResourceModel]{
	ServiceName: "haproxy",
	TypeName:    "backend",

	ResourceSchema: backendResourceSchema(),

	FromModel: convertBackendSchemaToStruct,
	ToModel:   convertBackendStructToSchema,

	GetID: func(m *backendResourceModel) types.String { return m.Id },
	SetID: func(m *backendResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *haproxy.Backend) (string, error) {
		return c.Haproxy().AddBackend(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*haproxy.Backend, error) {
		return c.Haproxy().GetBackend(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *haproxy.Backend) error {
		return c.Haproxy().UpdateBackend(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Haproxy().DeleteBackend(ctx, id)
	},
}
