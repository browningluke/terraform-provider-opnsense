package caddy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/caddy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// accessListDefinition is opnsense_caddy_access_list.
var accessListDefinition = generic.Definition[caddy.AccessList, accessListResourceModel]{
	ServiceName: "caddy",
	TypeName:    "access_list",

	ResourceSchema:   accessListResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(accessListResourceSchema(), "id"),

	FromModel: convertAccessListSchemaToStruct,
	ToModel:   convertAccessListStructToSchema,

	GetID: func(m *accessListResourceModel) types.String { return m.Id },
	SetID: func(m *accessListResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *caddy.AccessList) (string, error) {
		return c.Caddy().AddAccessList(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*caddy.AccessList, error) {
		return c.Caddy().GetAccessList(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *caddy.AccessList) error {
		return c.Caddy().UpdateAccessList(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Caddy().DeleteAccessList(ctx, id)
	},
}
