package ids

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/ids"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// policyDefinition is opnsense_ids_policy. The client's CRUD calls apply the
// change with ids/service/reconfigure. OPNsense stores rulesets by the UUID of
// their file entry; Terraform uses file names, mapped in the closures below.
var policyDefinition = generic.Definition[ids.Policy, policyResourceModel]{
	ServiceName: "ids",
	TypeName:    "policy",

	ResourceSchema:   policyResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(policyResourceSchema(), "id"),

	FromModel: convertPolicySchemaToStruct,
	ToModel:   convertPolicyStructToSchema,

	GetID: func(m *policyResourceModel) types.String { return m.Id },
	SetID: func(m *policyResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, p *ids.Policy) (string, error) {
		if err := policyRulesetsToIDs(ctx, c, p); err != nil {
			return "", err
		}
		return c.Ids().AddPolicy(ctx, p)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*ids.Policy, error) {
		p, err := c.Ids().GetPolicy(ctx, id)
		if err != nil || len(p.Rulesets) == 0 {
			return p, err
		}
		names, err := c.Ids().PolicyRulesetNames(ctx)
		if err != nil {
			return nil, err
		}
		// A UUID with no name is a ruleset disabled since; keeping it makes the plan show a change.
		for i, rid := range p.Rulesets {
			if name, ok := names[rid]; ok {
				p.Rulesets[i] = name
			}
		}
		return p, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, p *ids.Policy) error {
		if err := policyRulesetsToIDs(ctx, c, p); err != nil {
			return err
		}
		return c.Ids().UpdatePolicy(ctx, id, p)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Ids().DeletePolicy(ctx, id)
	},
}

// policyRulesetsToIDs replaces the ruleset file names in p with the UUIDs OPNsense expects.
func policyRulesetsToIDs(ctx context.Context, c opnsense.Client, p *ids.Policy) error {
	if len(p.Rulesets) == 0 {
		return nil
	}
	names, err := c.Ids().PolicyRulesetNames(ctx)
	if err != nil {
		return err
	}
	byName := make(map[string]string, len(names))
	for id, name := range names {
		byName[name] = id
	}
	for i, name := range p.Rulesets {
		id, ok := byName[name]
		if !ok {
			return fmt.Errorf("ruleset %q is not enabled: a policy can only use enabled rulesets (opnsense_ids_ruleset)", name)
		}
		p.Rulesets[i] = id
	}
	return nil
}
