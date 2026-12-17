package trust

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/trust"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// settingsDefinition is opnsense_trust_settings, a singleton: the generic
// package turns create into an import hint and delete into a state-only removal.
var settingsDefinition = generic.Definition[trust.TrustSettings, settingsResourceModel]{
	ServiceName: "trust",
	TypeName:    "settings",

	ResourceSchema:   settingsResourceSchema(),
	DataSourceSchema: settingsDataSourceSchema(),

	FromModel: convertSettingsSchemaToStruct,
	ToModel:   convertSettingsStructToSchema,

	GetID: func(*settingsResourceModel) types.String { return types.StringValue("trust_settings") },
	SetID: func(m *settingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*trust.TrustSettings, error) {
		result, err := c.Trust().SettingsGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Trust, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *trust.TrustSettings) error {
		_, err := c.Trust().SettingsSet(ctx, s)
		return err
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Trust().Client().ReconfigureService(ctx, "/trust/settings/reconfigure")
	},
}
