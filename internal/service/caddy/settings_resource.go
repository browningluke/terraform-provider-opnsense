package caddy

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/caddy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "caddy_settings"

// settingsDefinition is opnsense_caddy_settings, a singleton: the generic package
// turns create into an import hint and delete into a state-only removal.
var settingsDefinition = generic.Definition[caddy.General, settingsResourceModel]{
	ServiceName: "caddy",
	TypeName:    "settings",

	ResourceSchema:   settingsResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(settingsResourceSchema()),

	FromModel: convertSettingsSchemaToStruct,
	ToModel:   convertSettingsStructToSchema,

	GetID: func(*settingsResourceModel) types.String { return types.StringValue(settingsID) },
	SetID: func(m *settingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*caddy.General, error) {
		result, err := c.Caddy().GeneralGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Caddy.General, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *caddy.General) error {
		res, err := c.Caddy().GeneralSet(ctx, &caddy.GeneralBody{General: *s})
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the Caddy settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Caddy().Client().ReconfigureService(ctx, "/caddy/service/reconfigure")
	},
}
