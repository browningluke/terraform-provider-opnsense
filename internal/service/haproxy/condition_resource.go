package haproxy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/haproxy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// conditionDefinition is opnsense_haproxy_condition. There is no data source.
var conditionDefinition = generic.Definition[haproxy.Acl, conditionResourceModel]{
	ServiceName: "haproxy",
	TypeName:    "condition",

	ResourceSchema: conditionResourceSchema(),

	FromModel: convertConditionSchemaToStruct,
	ToModel:   convertConditionStructToSchema,

	GetID: func(m *conditionResourceModel) types.String { return m.Id },
	SetID: func(m *conditionResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *haproxy.Acl) (string, error) {
		return c.Haproxy().AddAcl(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*haproxy.Acl, error) {
		return c.Haproxy().GetAcl(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *haproxy.Acl) error {
		return c.Haproxy().UpdateAcl(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Haproxy().DeleteAcl(ctx, id)
	},
}
