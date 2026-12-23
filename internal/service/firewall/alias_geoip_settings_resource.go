package firewall

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/firewall"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const aliasGeoIPSettingsID = "firewall_alias_geoip_settings"

type aliasGeoIPSettingsResourceModel struct {
	URL types.String `tfsdk:"url"`
	Id  types.String `tfsdk:"id"`
}

func aliasGeoIPSettingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "GeoIP settings for firewall aliases (Firewall > Aliases > GeoIP settings). " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + aliasGeoIPSettingsID + "\"`); " +
			"destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"url": schema.StringAttribute{
				MarkdownDescription: "Location to fetch geoip address ranges from. Refer to the OPNsense documentation for further details. " +
					"Sensitive, since a MaxMind download URL contains the license key. Empty clears it. Unset keeps the current value.",
				Optional:      true,
				Computed:      true,
				Sensitive:     true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + aliasGeoIPSettingsID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

// aliasGeoIPSettingsDefinition is opnsense_firewall_alias_geoip_settings, a singleton:
// the generic package turns create into an import hint and delete into a state-only removal.
// Based on browningluke/terraform-provider-opnsense#176 by @brennanneoh.
var aliasGeoIPSettingsDefinition = generic.Definition[firewall.AliasGeoIP, aliasGeoIPSettingsResourceModel]{
	ServiceName: "firewall",
	TypeName:    "alias_geoip_settings",

	ResourceSchema:   aliasGeoIPSettingsResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(aliasGeoIPSettingsResourceSchema()),

	FromModel: func(m *aliasGeoIPSettingsResourceModel) (*firewall.AliasGeoIP, error) {
		return &firewall.AliasGeoIP{URL: m.URL.ValueString()}, nil
	},
	ToModel: func(s *firewall.AliasGeoIP) (*aliasGeoIPSettingsResourceModel, error) {
		return &aliasGeoIPSettingsResourceModel{URL: types.StringValue(s.URL), Id: types.StringValue(aliasGeoIPSettingsID)}, nil
	},

	GetID: func(*aliasGeoIPSettingsResourceModel) types.String { return types.StringValue(aliasGeoIPSettingsID) },
	SetID: func(m *aliasGeoIPSettingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*firewall.AliasGeoIP, error) {
		result, err := c.Firewall().AliasGeoIPGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Alias.GeoIP, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *firewall.AliasGeoIP) error {
		res, err := c.Firewall().AliasGeoIPSet(ctx, &firewall.AliasGeoIPBody{GeoIP: *s})
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the alias GeoIP settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Firewall().Client().ReconfigureService(ctx, "/firewall/alias/reconfigure")
	},
}
