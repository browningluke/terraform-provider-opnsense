package diagnostics

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/diagnostics"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// netflowDefinition is opnsense_diagnostics_netflow, a singleton with no
// data source.
var netflowDefinition = generic.Definition[diagnostics.Netflow, netflowResourceModel]{
	ServiceName: "diagnostics",
	TypeName:    "netflow",

	ResourceSchema: netflowResourceSchema(),

	FromModel: convertNetflowSchemaToStruct,
	ToModel:   convertNetflowStructToSchema,
	MergeWriteOnly: func(prior, read *netflowResourceModel) {
		hideLocalTarget(read, prior.Targets)
	},

	GetID: func(*netflowResourceModel) types.String { return types.StringValue("netflow_settings") },
	SetID: func(m *netflowResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*diagnostics.Netflow, error) {
		result, err := c.Diagnostics().NetflowGetConfig(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Netflow, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, n *diagnostics.Netflow) error {
		result, err := c.Diagnostics().NetflowSetConfig(ctx, n)
		if err != nil {
			return err
		}
		// Validation errors come back as HTTP 200 with result "failed".
		if result.Result != "saved" {
			return fmt.Errorf("OPNsense rejected the netflow config (result: %q), check interfaces and targets", result.Result)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		_, err := c.Diagnostics().NetflowReconfigure(ctx)
		return err
	},
}
