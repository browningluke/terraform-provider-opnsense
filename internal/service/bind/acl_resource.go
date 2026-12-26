package bind

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/bind"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// aclDefinition is opnsense_bind_acl.
var aclDefinition = generic.Definition[bind.Acl, aclResourceModel]{
	ServiceName: "bind",
	TypeName:    "acl",

	ResourceSchema:   aclResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(aclResourceSchema(), "id"),

	FromModel: convertAclSchemaToStruct,
	ToModel:   convertAclStructToSchema,

	GetID: func(m *aclResourceModel) types.String { return m.Id },
	SetID: func(m *aclResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *bind.Acl) (string, error) {
		return c.Bind().AddAcl(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*bind.Acl, error) {
		return c.Bind().GetAcl(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *bind.Acl) error {
		return c.Bind().UpdateAcl(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Bind().DeleteAcl(ctx, id)
	},
}
