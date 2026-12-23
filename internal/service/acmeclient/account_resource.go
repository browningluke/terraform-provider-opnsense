package acmeclient

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/acmeclient"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// accountDefinition is opnsense_acmeclient_account.
var accountDefinition = generic.Definition[acmeclient.Account, accountResourceModel]{
	ServiceName: "acmeclient",
	TypeName:    "account",

	ResourceSchema:   accountResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(accountResourceSchema(), "id"),

	FromModel: convertAccountSchemaToStruct,
	ToModel:   convertAccountStructToSchema,

	GetID: func(m *accountResourceModel) types.String { return m.Id },
	SetID: func(m *accountResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *acmeclient.Account) (string, error) {
		return c.Acmeclient().AddAccount(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*acmeclient.Account, error) {
		return c.Acmeclient().GetAccount(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *acmeclient.Account) error {
		return c.Acmeclient().UpdateAccount(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Acmeclient().DeleteAccount(ctx, id)
	},
}
