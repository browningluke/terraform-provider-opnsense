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

// dhcpv6SettingsDefinition is opnsense_kea_dhcpv6_settings, a singleton: the
// generic package turns create into an import hint and delete into a
// state-only removal.
var dhcpv6SettingsDefinition = generic.Definition[kea.DHCPv6General, dhcpv6SettingsResourceModel]{
	ServiceName: "kea",
	TypeName:    "dhcpv6_settings",

	ResourceSchema:   dhcpv6SettingsResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(dhcpv6SettingsResourceSchema()),

	FromModel: convertDhcpv6SettingsSchemaToStruct,
	ToModel:   convertDhcpv6SettingsStructToSchema,

	GetID: func(*dhcpv6SettingsResourceModel) types.String { return types.StringValue(dhcpv6SettingsID) },
	SetID: func(m *dhcpv6SettingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*kea.DHCPv6General, error) {
		res, err := c.Kea().SettingsDHCPv6Get(ctx)
		if err != nil {
			return nil, err
		}
		return &res.DHCPv6.General, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, g *kea.DHCPv6General) error {
		// The set body carries every section, so send the unmanaged ones back as read.
		cur, err := c.Kea().SettingsDHCPv6Get(ctx)
		if err != nil {
			return err
		}
		cur.DHCPv6.General = *g
		res, err := c.Kea().SettingsDHCPv6Update(ctx, &cur.DHCPv6)
		if err != nil {
			return err
		}
		if res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the Kea DHCPv6 settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Kea().Client().ReconfigureService(ctx, "/kea/service/reconfigure")
	},
}
