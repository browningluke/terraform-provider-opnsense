package monit

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/monit"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// settingsDefinition is opnsense_monit_settings, a singleton: the generic
// package turns create into an import hint and delete into a state-only
// removal. The data source stays hand-written because it hides the passwords.
var settingsDefinition = generic.Definition[monit.Settings, settingsResourceModel]{
	ServiceName: "monit",
	TypeName:    "settings",

	ResourceSchema: settingsResourceSchema(),

	FromModel: convertSettingsSchemaToStruct,
	ToModel:   convertSettingsStructToSchema,

	GetID: func(*settingsResourceModel) types.String { return types.StringValue(settingsID) },
	SetID: func(m *settingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*monit.Settings, error) {
		result, err := c.Monit().SettingsGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Monit.General, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *monit.Settings) error {
		res, err := c.Monit().SettingsSet(ctx, &monit.SettingsGeneral{General: *s})
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the Monit settings: %+v", res)
		}
		return nil
	},
	// The generated SettingsReconfigure doesn't check the status; this does,
	// and tolerates a disabled Monit that isn't running (OPNsense 26.7.6+).
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Monit().Client().ReconfigureService(ctx, "/monit/service/reconfigure")
	},
}
