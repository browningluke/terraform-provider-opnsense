package auth

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/auth"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// groupDefinition is opnsense_auth_group.
var groupDefinition = generic.Definition[auth.Group, groupResourceModel]{
	ServiceName: "auth",
	TypeName:    "group",

	ResourceSchema:   groupResourceSchema(),
	DataSourceSchema: groupDataSourceSchema(),

	FromModel: convertGroupSchemaToStruct,
	ToModel:   convertGroupStructToSchema,

	GetID: func(m *groupResourceModel) types.String { return m.Id },
	SetID: func(m *groupResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *auth.Group) (string, error) {
		return c.Auth().AddGroup(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*auth.Group, error) {
		return c.Auth().GetGroup(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *auth.Group) error {
		// Unmanaged lists (nil, see managedList): send what OPNsense has now,
		// so this update does not undo changes made elsewhere.
		if v.Member == nil || v.Privilege == nil {
			current, err := c.Auth().GetGroup(ctx, id)
			if err != nil {
				return fmt.Errorf("unable to read group before update: %w", err)
			}
			if v.Member == nil {
				v.Member = current.Member
			}
			if v.Privilege == nil {
				v.Privilege = current.Privilege
			}
		}
		return c.Auth().UpdateGroup(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Auth().DeleteGroup(ctx, id)
	},

	MergeWriteOnly: mergeGroupWriteOnly,
}
