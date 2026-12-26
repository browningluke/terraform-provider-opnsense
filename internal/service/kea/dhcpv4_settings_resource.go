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

// dhcpv4SettingsDefinition is opnsense_kea_dhcpv4_settings, a singleton: the
// generic package turns create into an import hint and delete into a
// state-only removal.
var dhcpv4SettingsDefinition = generic.Definition[kea.DHCPv4General, dhcpv4SettingsResourceModel]{
	ServiceName: "kea",
	TypeName:    "dhcpv4_settings",

	ResourceSchema:   dhcpv4SettingsResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(dhcpv4SettingsResourceSchema()),

	FromModel: convertDhcpv4SettingsSchemaToStruct,
	ToModel:   convertDhcpv4SettingsStructToSchema,

	GetID: func(*dhcpv4SettingsResourceModel) types.String { return types.StringValue(dhcpv4SettingsID) },
	SetID: func(m *dhcpv4SettingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*kea.DHCPv4General, error) {
		res, err := c.Kea().SettingsDHCPv4Get(ctx)
		if err != nil {
			return nil, err
		}
		return &res.DHCPv4.General, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, g *kea.DHCPv4General) error {
		// The set body carries every section, so send the unmanaged ones back as read.
		cur, err := c.Kea().SettingsDHCPv4Get(ctx)
		if err != nil {
			return err
		}
		cur.DHCPv4.General = *g
		res, err := c.Kea().SettingsDHCPv4Update(ctx, &cur.DHCPv4)
		if err != nil {
			return err
		}
		if res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the Kea DHCPv4 settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Kea().Client().ReconfigureService(ctx, "/kea/service/reconfigure")
	},
}
