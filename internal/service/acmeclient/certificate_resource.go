package acmeclient

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/acmeclient"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// certificateDefinition is opnsense_acmeclient_certificate.
var certificateDefinition = generic.Definition[acmeclient.Certificate, certificateResourceModel]{
	ServiceName: "acmeclient",
	TypeName:    "certificate",

	ResourceSchema:   certificateResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(certificateResourceSchema(), "id"),

	FromModel: convertCertificateSchemaToStruct,
	ToModel:   convertCertificateStructToSchema,

	GetID: func(m *certificateResourceModel) types.String { return m.Id },
	SetID: func(m *certificateResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *acmeclient.Certificate) (string, error) {
		return c.Acmeclient().AddCertificate(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*acmeclient.Certificate, error) {
		return c.Acmeclient().GetCertificate(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *acmeclient.Certificate) error {
		return c.Acmeclient().UpdateCertificate(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Acmeclient().DeleteCertificate(ctx, id)
	},
}
