package nodeexporter

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/nodeexporter"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// settingsDefinition is opnsense_node_exporter_settings, a singleton: the generic
// package turns create into an import hint and delete into a state-only removal.
var settingsDefinition = generic.Definition[nodeexporter.General, settingsResourceModel]{
	ServiceName: "node_exporter",
	TypeName:    "settings",

	ResourceSchema:   settingsResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(settingsResourceSchema()),

	FromModel: convertSettingsSchemaToStruct,
	ToModel:   convertSettingsStructToSchema,

	GetID: func(*settingsResourceModel) types.String { return types.StringValue(settingsID) },
	SetID: func(m *settingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*nodeexporter.General, error) {
		result, err := c.Nodeexporter().GeneralGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.General, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *nodeexporter.General) error {
		res, err := c.Nodeexporter().GeneralSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the node exporter settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Nodeexporter().Client().ReconfigureService(ctx, "/nodeexporter/service/reconfigure")
	},
}
