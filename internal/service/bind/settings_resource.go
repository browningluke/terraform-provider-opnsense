package bind

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/bind"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// settingsDefinition is opnsense_bind_settings, a singleton: the generic
// package turns create into an import hint and delete into a state-only removal.
var settingsDefinition = generic.Definition[bind.General, settingsResourceModel]{
	ServiceName: "bind",
	TypeName:    "settings",

	ResourceSchema:   settingsResourceSchema(),
	DataSourceSchema: settingsDataSourceSchema(),

	FromModel:      convertSettingsSchemaToStruct,
	ToModel:        convertSettingsStructToSchema,
	MergeWriteOnly: mergeSettingsWriteOnly,

	GetID: func(*settingsResourceModel) types.String { return types.StringValue(settingsID) },
	SetID: func(m *settingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*bind.General, error) {
		result, err := c.Bind().GeneralGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.General, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *bind.General) error {
		res, err := c.Bind().GeneralSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the BIND settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Bind().Client().ReconfigureService(ctx, "/bind/service/reconfigure")
	},
}
