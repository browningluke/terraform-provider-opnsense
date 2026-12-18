package trafficshaper

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/trafficshaper"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ruleDefinition is opnsense_trafficshaper_rule.
var ruleDefinition = generic.Definition[trafficshaper.Rule, ruleResourceModel]{
	ServiceName: "trafficshaper",
	TypeName:    "rule",

	ResourceSchema:   ruleResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(ruleResourceSchema(), "id"),

	FromModel: convertRuleSchemaToStruct,
	ToModel:   convertRuleStructToSchema,

	GetID: func(m *ruleResourceModel) types.String { return m.Id },
	SetID: func(m *ruleResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *trafficshaper.Rule) (string, error) {
		return c.Trafficshaper().AddRule(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*trafficshaper.Rule, error) {
		return c.Trafficshaper().GetRule(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *trafficshaper.Rule) error {
		return c.Trafficshaper().UpdateRule(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Trafficshaper().DeleteRule(ctx, id)
	},
}
