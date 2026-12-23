package firewallmap

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/firewallmap"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// settingsDefinition is opnsense_firewallmap_settings, a singleton: the generic
// package turns create into an import hint and delete into a state-only removal.
var settingsDefinition = generic.Definition[firewallmap.SettingsGeneral, settingsResourceModel]{
	ServiceName: "firewallmap",
	TypeName:    "settings",

	ResourceSchema:   settingsResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(settingsResourceSchema()),

	FromModel: convertSettingsSchemaToStruct,
	ToModel:   convertSettingsStructToSchema,

	GetID: func(*settingsResourceModel) types.String { return types.StringValue(settingsID) },
	SetID: func(m *settingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*firewallmap.SettingsGeneral, error) {
		result, err := c.Firewallmap().SettingsGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Firewallmap.General, nil
	},
	// Posts only the general section, so the write-only keys and the profiles stay as they are.
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *firewallmap.SettingsGeneral) error {
		res, err := c.Firewallmap().SettingsSet(ctx, &firewallmap.Settings{General: *s})
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the Firewall Map+ settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Firewallmap().Client().ReconfigureService(ctx, "/firewallmap/service/reconfigure")
	},
}
