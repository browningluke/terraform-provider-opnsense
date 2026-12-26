package dyndns

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/dyndns"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// settingsDefinition is opnsense_dyndns_settings, a singleton: the generic
// package turns create into an import hint and delete into a state-only removal.
var settingsDefinition = generic.Definition[dyndns.General, dyndnsSettingsResourceModel]{
	ServiceName: "dyndns",
	TypeName:    "settings",

	ResourceSchema:   dyndnsSettingsResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(dyndnsSettingsResourceSchema()),

	FromModel: convertDyndnsSettingsSchemaToStruct,
	ToModel:   convertDyndnsSettingsStructToSchema,

	GetID: func(*dyndnsSettingsResourceModel) types.String { return types.StringValue(dyndnsSettingsID) },
	SetID: func(m *dyndnsSettingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*dyndns.General, error) {
		result, err := c.Dyndns().SettingsGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Ddclient.General, nil
	},
	// Posts only the general section, so the accounts stay as they are.
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *dyndns.General) error {
		res, err := c.Dyndns().SettingsUpdate(ctx, &dyndns.Settings{General: *s})
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the Dynamic DNS settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Dyndns().Client().ReconfigureService(ctx, "/dyndns/service/reconfigure")
	},
}
