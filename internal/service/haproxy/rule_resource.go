package haproxy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/haproxy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ruleDefinition is opnsense_haproxy_rule. There is no data source.
var ruleDefinition = generic.Definition[haproxy.Action, ruleResourceModel]{
	ServiceName: "haproxy",
	TypeName:    "rule",

	ResourceSchema: ruleResourceSchema(),

	FromModel: convertRuleSchemaToStruct,
	ToModel:   convertRuleStructToSchema,

	GetID: func(m *ruleResourceModel) types.String { return m.Id },
	SetID: func(m *ruleResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *haproxy.Action) (string, error) {
		return c.Haproxy().AddAction(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*haproxy.Action, error) {
		return c.Haproxy().GetAction(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *haproxy.Action) error {
		return c.Haproxy().UpdateAction(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Haproxy().DeleteAction(ctx, id)
	},
	ConfigValidators: func(ctx context.Context) []resource.ConfigValidator {
		var v []resource.ConfigValidator
		// Each type-specific attribute is required for, and only allowed with, its type.
		for _, d := range [][2]string{
			{"use_backend", "use_backend"},
			{"http_request_action", "http-request"},
			{"http_request_option", "http-request"},
		} {
			v = append(v,
				validators.RequiredWhenStringEqualsOneOf(path.MatchRoot(d[0]), path.MatchRoot("type"), []string{d[1]}),
				validators.RequiresStringEqualsOneOf(path.MatchRoot(d[0]), path.MatchRoot("type"), []string{d[1]}),
			)
		}
		return v
	},
}
