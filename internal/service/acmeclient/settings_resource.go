package acmeclient

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/acmeclient"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "acmeclient_settings"

// settingsDefinition is opnsense_acmeclient_settings, a singleton: the generic
// package turns create into an import hint and delete into a state-only removal.
var settingsDefinition = generic.Definition[acmeclient.Settings, settingsResourceModel]{
	ServiceName: "acmeclient",
	TypeName:    "settings",

	ResourceSchema:   settingsResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(settingsResourceSchema()),

	FromModel: convertSettingsSchemaToStruct,
	ToModel:   convertSettingsStructToSchema,

	GetID: func(*settingsResourceModel) types.String { return types.StringValue(settingsID) },
	SetID: func(m *settingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*acmeclient.Settings, error) {
		result, err := c.Acmeclient().SettingsGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.AcmeClient.Settings, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *acmeclient.Settings) error {
		res, err := c.Acmeclient().SettingsSet(ctx, &acmeclient.SettingsBody{Settings: *s})
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the ACME client settings: %+v", res)
		}
		return nil
	},
	// The GUI's apply: reconfigure, then sync the renewal cron job and the
	// HAProxy objects with the enabled flags (both calls are idempotent).
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		ac := c.Acmeclient()
		if err := ac.Client().ReconfigureService(ctx, "/acmeclient/service/reconfigure"); err != nil {
			return err
		}
		if res, err := ac.SettingsFetchCronIntegration(ctx); err != nil {
			return err
		} else if res.Result == "unable to add cron" || res.Result == "unable to delete cron" {
			return fmt.Errorf("ACME client cron integration: %s", res.Result)
		}
		_, err := ac.SettingsFetchHAProxyIntegration(ctx)
		return err
	},
}
