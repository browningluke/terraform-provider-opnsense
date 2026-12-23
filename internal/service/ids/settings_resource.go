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

// settingsDefinition is opnsense_ids_settings, a singleton: the generic package
// turns create into an import hint and delete into a state-only removal.
var settingsDefinition = generic.Definition[ids.SettingsGeneral, settingsResourceModel]{
	ServiceName: "ids",
	TypeName:    "settings",

	ResourceSchema:   settingsResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(settingsResourceSchema()),

	FromModel: convertSettingsSchemaToStruct,
	ToModel:   convertSettingsStructToSchema,

	GetID: func(*settingsResourceModel) types.String { return types.StringValue(settingsID) },
	SetID: func(m *settingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*ids.SettingsGeneral, error) {
		result, err := c.Ids().SettingsGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.IDS.General, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *ids.SettingsGeneral) error {
		res, err := c.Ids().SettingsSet(ctx, &ids.SettingsBody{General: *s})
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the IDS settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Ids().Client().ReconfigureService(ctx, "/ids/service/reconfigure")
	},
}
