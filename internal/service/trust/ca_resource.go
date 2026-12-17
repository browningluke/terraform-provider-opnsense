package trust

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/trust"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// caDefinition is opnsense_trust_ca.
var caDefinition = generic.Definition[trust.Ca, caResourceModel]{
	ServiceName: "trust",
	TypeName:    "ca",

	ResourceSchema:   caResourceSchema(),
	DataSourceSchema: caDataSourceSchema(),

	FromModel: convertCaSchemaToStruct,
	ToModel:   convertCaStructToSchema,

	GetID: func(m *caResourceModel) types.String { return m.Id },
	SetID: func(m *caResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *trust.Ca) (string, error) {
		return c.Trust().AddCa(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*trust.Ca, error) {
		return c.Trust().GetCa(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *trust.Ca) error {
		return c.Trust().UpdateCa(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Trust().DeleteCa(ctx, id)
	},

	// action and lifetime only drive generation and are not read back. Key
	// material and validity dates keep their first value: OPNsense
	// re-encodes them and reissues on some edits.
	MergeWriteOnly: func(prior, read *caResourceModel) {
		if !prior.Action.IsNull() && !prior.Action.IsUnknown() {
			read.Action = prior.Action
		}
		if !prior.Lifetime.IsNull() && !prior.Lifetime.IsUnknown() {
			read.Lifetime = prior.Lifetime
		}
		if s := prior.Crt.ValueString(); s != "" {
			read.Crt = prior.Crt
		}
		if s := prior.Prv.ValueString(); s != "" {
			read.Prv = prior.Prv
		}
		if s := prior.CrtPayload.ValueString(); s != "" {
			read.CrtPayload = prior.CrtPayload
		}
		if s := prior.PrvPayload.ValueString(); s != "" {
			read.PrvPayload = prior.PrvPayload
		}
		if s := prior.ValidFrom.ValueString(); s != "" {
			read.ValidFrom = prior.ValidFrom
		}
		if s := prior.ValidTo.ValueString(); s != "" {
			read.ValidTo = prior.ValidTo
		}
	},
}
