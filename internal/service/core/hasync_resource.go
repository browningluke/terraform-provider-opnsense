package core

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/core"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// hasyncDefinition is the opnsense_high_availability resource, a singleton.
// Its data source hides the password, so it uses a smaller model and stays
// in hasync_data_source.go.
var hasyncDefinition = generic.Definition[core.HasyncSettings, hasyncResourceModel]{
	ServiceName: "high_availability",

	ResourceSchema: hasyncResourceSchema(),

	FromModel: func(m *hasyncResourceModel) (*core.HasyncSettings, error) {
		return convertHasyncSchemaToStruct(m), nil
	},
	ToModel: func(s *core.HasyncSettings) (*hasyncResourceModel, error) {
		return convertHasyncStructToSchema(s), nil
	},

	GetID: func(*hasyncResourceModel) types.String { return types.StringValue(hasyncID) },
	SetID: func(m *hasyncResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*core.HasyncSettings, error) {
		result, err := c.Core().HasyncGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Hasync, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *core.HasyncSettings) error {
		res, err := c.Core().HasyncSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("HA sync settings not saved: %+v", res)
		}
		return nil
	},
	// The generated HasyncReconfigure does not check the returned status.
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Core().Client().ReconfigureService(ctx, "/core/hasync/reconfigure")
	},
}
