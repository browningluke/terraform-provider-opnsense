package firewall

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/firewall"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// sourceNatSettingsDefinition is opnsense_firewall_source_nat_settings, a
// singleton: the generic package turns create into an import hint and delete
// into a state-only removal.
var sourceNatSettingsDefinition = generic.Definition[firewall.SourceNatGeneral, sourceNatSettingsResourceModel]{
	ServiceName: "firewall",
	TypeName:    "source_nat_settings",

	ResourceSchema:   sourceNatSettingsResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(sourceNatSettingsResourceSchema()),

	FromModel: convertSourceNatSettingsSchemaToStruct,
	ToModel:   convertSourceNatSettingsStructToSchema,

	GetID: func(*sourceNatSettingsResourceModel) types.String { return types.StringValue(sourceNatSettingsID) },
	SetID: func(m *sourceNatSettingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*firewall.SourceNatGeneral, error) {
		result, err := c.Firewall().SourceNatGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Filter.General, nil
	},
	// Posts only the general section, so the rules stay as they are.
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *firewall.SourceNatGeneral) error {
		res, err := c.Firewall().SourceNatUpdate(ctx, &firewall.SourceNatFilter{General: *s})
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the source NAT mode: %+v", res)
		}
		return nil
	},
	// The mode takes effect once the ruleset is reloaded.
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Firewall().Client().ReconfigureService(ctx, "/firewall/source_nat/apply")
	},
}
