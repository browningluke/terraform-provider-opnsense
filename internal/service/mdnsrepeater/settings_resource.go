package mdnsrepeater

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/mdnsrepeater"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// settingsDefinition is opnsense_mdnsrepeater_settings, a singleton.
var settingsDefinition = generic.Definition[mdnsrepeater.Settings, settingsResourceModel]{
	ServiceName: "mdnsrepeater",
	TypeName:    "settings",

	ResourceSchema:   settingsResourceSchema(),
	DataSourceSchema: settingsDataSourceSchema(),

	FromModel: convertSettingsSchemaToStruct,
	ToModel:   convertSettingsStructToSchema,

	GetID: func(*settingsResourceModel) types.String { return types.StringValue(settingsId) },
	SetID: func(m *settingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*mdnsrepeater.Settings, error) {
		result, err := c.Mdnsrepeater().SettingsGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.MDNSRepeater, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *mdnsrepeater.Settings) error {
		_, err := c.Mdnsrepeater().SettingsSet(ctx, s)
		return err
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		_, err := c.Mdnsrepeater().SettingsReconfigure(ctx)
		return err
	},
	ConfigValidators: func(context.Context) []resource.ConfigValidator {
		return []resource.ConfigValidator{twoInterfacesWhenEnabled{}}
	},
}

// twoInterfacesWhenEnabled rejects enabling the repeater on a single
// interface. OPNsense accepts that config, but the daemon then fails to start.
type twoInterfacesWhenEnabled struct{}

func (twoInterfacesWhenEnabled) Description(context.Context) string {
	return "interfaces must list at least 2 interfaces when enabled is true"
}

func (v twoInterfacesWhenEnabled) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (twoInterfacesWhenEnabled) ValidateResource(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data settingsResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.Enabled.IsUnknown() || data.Interfaces.IsUnknown() || data.Interfaces.IsNull() {
		return
	}
	if data.Enabled.ValueBool() && len(data.Interfaces.Elements()) < 2 {
		resp.Diagnostics.AddAttributeError(
			path.Root("interfaces"),
			"Not Enough Interfaces",
			"The mDNS repeater requires at least 2 interfaces when enabled.",
		)
	}
}
