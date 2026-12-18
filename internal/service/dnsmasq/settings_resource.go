package dnsmasq

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/dnsmasq"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// settingsDefinition is opnsense_dnsmasq_settings, a singleton: the generic
// package turns create into an import hint and delete into a state-only removal.
var settingsDefinition = generic.Definition[dnsmasq.GeneralSettings, settingsResourceModel]{
	ServiceName: "dnsmasq",
	TypeName:    "settings",

	ResourceSchema:   settingsResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(settingsResourceSchema()),

	FromModel: func(m *settingsResourceModel) (*dnsmasq.GeneralSettings, error) {
		return convertSettingsSchemaToStruct(m), nil
	},
	ToModel: func(s *dnsmasq.GeneralSettings) (*settingsResourceModel, error) {
		return convertSettingsStructToSchema(s), nil
	},

	GetID: func(*settingsResourceModel) types.String { return types.StringValue(settingsID) },
	SetID: func(m *settingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*dnsmasq.GeneralSettings, error) {
		result, err := c.Dnsmasq().GeneralSettingsGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Dnsmasq, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *dnsmasq.GeneralSettings) error {
		res, err := c.Dnsmasq().GeneralSettingsSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the dnsmasq settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Dnsmasq().Client().ReconfigureService(ctx, "/dnsmasq/service/reconfigure")
	},
}
