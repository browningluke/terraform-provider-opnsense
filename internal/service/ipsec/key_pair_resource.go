package ipsec

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/ipsec"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// keyPairDefinition is opnsense_ipsec_key_pair.
var keyPairDefinition = generic.Definition[ipsec.IPsecKeyPair, keyPairResourceModel]{
	ServiceName: "ipsec",
	TypeName:    "key_pair",

	ResourceSchema:   keyPairResourceSchema(),
	DataSourceSchema: keyPairDataSourceSchema(),

	FromModel: convertKeyPairSchemaToStruct,
	ToModel:   convertKeyPairStructToSchema,

	MergeWriteOnly: mergeKeyPairWriteOnly,

	GetID: func(m *keyPairResourceModel) types.String { return m.Id },
	SetID: func(m *keyPairResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *ipsec.IPsecKeyPair) (string, error) {
		return c.Ipsec().AddIPsecKeyPair(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*ipsec.IPsecKeyPair, error) {
		return c.Ipsec().GetIPsecKeyPair(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *ipsec.IPsecKeyPair) error {
		return c.Ipsec().UpdateIPsecKeyPair(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Ipsec().DeleteIPsecKeyPair(ctx, id)
	},
}
