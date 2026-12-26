package interfaces

import (
	"context"
	"errors"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/errs"
	"github.com/browningluke/opnsense-go/pkg/interfaces"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/browningluke/terraform-provider-opnsense/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// protectedInterfaces cannot be removed through this provider; OPNsense needs them.
var protectedInterfaces = map[string]bool{"wan": true, "lan": true}

var assignmentDefinition = generic.Definition[interfaces.Assignment, assignmentResourceModel]{
	ServiceName: "interfaces",
	TypeName:    "assignment",

	ResourceSchema:   assignmentResourceSchema(),
	DataSourceSchema: assignmentDataSourceSchema(),

	FromModel: convertAssignmentSchemaToStruct,
	ToModel:   convertAssignmentStructToSchema,

	GetID: func(m *assignmentResourceModel) types.String { return m.Id },
	SetID: func(m *assignmentResourceModel, id types.String) { m.Id = id },

	ConfigValidators: func(ctx context.Context) []resource.ConfigValidator {
		return []resource.ConfigValidator{
			validators.RequiredWhenStringEqualsOneOf(path.MatchRoot("ipv4_address"), path.MatchRoot("ipv4_type"), []string{"staticv4"}),
			validators.RequiredWhenStringEqualsOneOf(path.MatchRoot("ipv6_address"), path.MatchRoot("ipv6_type"), []string{"staticv6"}),
			validators.RequiredWhenStringEqualsOneOf(path.MatchRoot("track6_interface"), path.MatchRoot("ipv6_type"), []string{"track6", "idassoc6"}),
			// OPNsense only stores these for DHCPv6 and reads its default back otherwise.
			validators.RequiresStringEqualsOneOf(path.MatchRoot("dhcp6_ia_pd_len"), path.MatchRoot("ipv6_type"), []string{"dhcp6"}),
			validators.RequiresStringEqualsOneOf(path.MatchRoot("dhcp6_request_dns"), path.MatchRoot("ipv6_type"), []string{"dhcp6"}),
		}
	},

	Create: func(ctx context.Context, c opnsense.Client, a *interfaces.Assignment) (string, error) {
		return c.Interfaces().AddAssignment(ctx, a)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*interfaces.Assignment, error) {
		return c.Interfaces().GetAssignment(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, a *interfaces.Assignment) error {
		return c.Interfaces().UpdateAssignment(ctx, id, a)
	},
	Delete: func(ctx context.Context, c opnsense.Client, ifname string) error {
		if protectedInterfaces[ifname] {
			return fmt.Errorf("the %q assignment cannot be removed by this provider; use `terraform state rm` to stop managing it", ifname)
		}

		// OPNsense rejects removal of locked interfaces; clear the lock first.
		current, err := c.Interfaces().GetAssignment(ctx, ifname)
		if err != nil {
			var notFoundError *errs.NotFoundError
			if errors.As(err, &notFoundError) {
				return nil
			}
			return fmt.Errorf("unable to read interface assignment before delete: %w", err)
		}
		if tools.StringToBool(current.Lock) {
			current.Lock = "0"
			current.Identifier = ""
			if err := c.Interfaces().UpdateAssignment(ctx, ifname, current); err != nil {
				return fmt.Errorf("unable to unlock interface assignment: %w", err)
			}
		}

		return c.Interfaces().DeleteAssignment(ctx, ifname)
	},
}
