package trust

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/trust"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// certDefinition is opnsense_trust_cert.
var certDefinition = generic.Definition[trust.Cert, certResourceModel]{
	ServiceName: "trust",
	TypeName:    "cert",

	ResourceSchema:   certResourceSchema(),
	DataSourceSchema: certDataSourceSchema(),

	FromModel: convertCertSchemaToStruct,
	ToModel:   convertCertStructToSchema,

	GetID: func(m *certResourceModel) types.String { return m.Id },
	SetID: func(m *certResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *trust.Cert) (string, error) {
		return c.Trust().AddCert(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*trust.Cert, error) {
		return c.Trust().GetCert(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *trust.Cert) error {
		return c.Trust().UpdateCert(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Trust().DeleteCert(ctx, id)
	},

	// action and lifetime only drive generation and are not read back. Key
	// material and validity dates keep their first value: OPNsense
	// re-encodes them and reissues on some edits.
	MergeWriteOnly: func(prior, read *certResourceModel) {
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
