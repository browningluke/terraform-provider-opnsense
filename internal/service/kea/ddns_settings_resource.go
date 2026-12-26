package kea

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ddnsSettingsDefinition is opnsense_kea_ddns_settings, a singleton.
var ddnsSettingsDefinition = generic.Definition[kea.DdnsGeneral, ddnsSettingsResourceModel]{
	ServiceName: "kea",
	TypeName:    "ddns_settings",

	ResourceSchema:   ddnsSettingsResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(ddnsSettingsResourceSchema()),

	FromModel: convertDdnsSettingsSchemaToStruct,
	ToModel:   convertDdnsSettingsStructToSchema,

	GetID: func(*ddnsSettingsResourceModel) types.String { return types.StringValue(ddnsSettingsID) },
	SetID: func(m *ddnsSettingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*kea.DdnsGeneral, error) {
		res, err := c.Kea().SettingsDdnsGet(ctx)
		if err != nil {
			return nil, err
		}
		return &res.Ddns.General, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, g *kea.DdnsGeneral) error {
		res, err := c.Kea().SettingsDdnsUpdate(ctx, &kea.DdnsSettings{General: *g})
		if err != nil {
			return err
		}
		if res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the Kea DDNS settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Kea().Client().ReconfigureService(ctx, "/kea/service/reconfigure")
	},
}
