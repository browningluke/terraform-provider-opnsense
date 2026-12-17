package captiveportal

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/captiveportal"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// zoneDefinition is opnsense_captiveportal_zone. Templates stay hand-written:
// OPNsense rewrites their content, so the resource keeps the configured
// content and does not read it back.
var zoneDefinition = generic.Definition[captiveportal.Zone, zoneResourceModel]{
	ServiceName: "captiveportal",
	TypeName:    "zone",

	ResourceSchema:   zoneResourceSchema(),
	DataSourceSchema: zoneDataSourceSchema(),

	FromModel: convertZoneSchemaToStruct,
	ToModel:   convertZoneStructToSchema,

	GetID: func(m *zoneResourceModel) types.String { return m.Id },
	SetID: func(m *zoneResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, z *captiveportal.Zone) (string, error) {
		return c.Captiveportal().AddZone(ctx, z)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*captiveportal.Zone, error) {
		return c.Captiveportal().GetZone(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, z *captiveportal.Zone) error {
		return c.Captiveportal().UpdateZone(ctx, id, z)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Captiveportal().DeleteZone(ctx, id)
	},
}
