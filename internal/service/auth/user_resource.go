package auth

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/auth"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// userDefinition is opnsense_auth_user.
var userDefinition = generic.Definition[auth.User, userResourceModel]{
	ServiceName: "auth",
	TypeName:    "user",

	ResourceSchema:   userResourceSchema(),
	DataSourceSchema: userDataSourceSchema(),

	FromModel: convertUserSchemaToStruct,
	ToModel:   convertUserStructToSchema,

	GetID: func(m *userResourceModel) types.String { return m.Id },
	SetID: func(m *userResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *auth.User) (string, error) {
		return c.Auth().AddUser(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*auth.User, error) {
		return c.Auth().GetUser(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *auth.User) error {
		// Unmanaged lists (nil, see managedList): send what OPNsense has now,
		// so this update does not undo changes made elsewhere.
		if v.GroupMemberships == nil || v.Privilege == nil {
			current, err := c.Auth().GetUser(ctx, id)
			if err != nil {
				return fmt.Errorf("unable to read user before update: %w", err)
			}
			if v.GroupMemberships == nil {
				v.GroupMemberships = current.GroupMemberships
			}
			if v.Privilege == nil {
				v.Privilege = current.Privilege
			}
		}
		// An omitted password means "leave it alone" on update; only Create
		// asks OPNsense to scramble one.
		if v.Password == "" {
			v.ScrambledPassword = "0"
		}
		return c.Auth().UpdateUser(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Auth().DeleteUser(ctx, id)
	},

	MergeWriteOnly: mergeUserWriteOnly,
}
