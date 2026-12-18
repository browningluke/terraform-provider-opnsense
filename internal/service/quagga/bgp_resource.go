package quagga

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// bgpDefinition is opnsense_quagga_bgp, a singleton: the generic package
// turns create into an import hint and delete into a state-only removal.
var bgpDefinition = generic.Definition[quagga.QuaggaBGP, bgpResourceModel]{
	ServiceName: "quagga",
	TypeName:    "bgp",

	ResourceSchema:   bgpResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(bgpResourceSchema()),

	FromModel: convertBGPSchemaToStruct,
	ToModel:   convertBGPStructToSchema,

	GetID: func(*bgpResourceModel) types.String { return types.StringValue(bgpID) },
	SetID: func(m *bgpResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*quagga.QuaggaBGP, error) {
		result, err := c.Quagga().BGPGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.BGP, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *quagga.QuaggaBGP) error {
		res, err := c.Quagga().BGPSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the BGP settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Quagga().Client().ReconfigureService(ctx, "/quagga/service/reconfigure")
	},
}
