package interfaces

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/interfaces"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// settingsDefinition is opnsense_interfaces_settings, a singleton: the generic
// package turns create into an import hint and delete into a state-only removal.
var settingsDefinition = generic.Definition[interfaces.GlobalSettings, settingsResourceModel]{
	ServiceName: "interfaces",
	TypeName:    "settings",

	ResourceSchema:   settingsResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(settingsResourceSchema()),

	FromModel: convertSettingsSchemaToStruct,
	ToModel:   convertSettingsStructToSchema,

	GetID: func(*settingsResourceModel) types.String { return types.StringValue(settingsID) },
	SetID: func(m *settingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*interfaces.GlobalSettings, error) {
		result, err := c.Interfaces().SettingsGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Settings, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *interfaces.GlobalSettings) error {
		res, err := c.Interfaces().SettingsSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the interface settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Interfaces().Client().ReconfigureService(ctx, "/interfaces/settings/reconfigure")
	},
}
