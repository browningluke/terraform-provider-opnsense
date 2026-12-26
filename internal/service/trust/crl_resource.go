package trust

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/errs"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/trust"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// crlDefinition is opnsense_trust_crl. OPNsense keys CRLs by the CA's refid
// instead of a UUID: get/set/del take the caref, and get answers an empty
// description when the CA has no CRL.
var crlDefinition = generic.Definition[trust.Crl, crlResourceModel]{
	ServiceName: "trust",
	TypeName:    "crl",

	ResourceSchema:   crlResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(crlResourceSchema(), "id"),

	FromModel: convertCrlSchemaToStruct,
	ToModel:   convertCrlStructToSchema,

	GetID: func(m *crlResourceModel) types.String { return m.Id },
	SetID: func(m *crlResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *trust.Crl) (string, error) {
		// set would silently replace a CRL created elsewhere, revocations included.
		if _, err := readCrl(ctx, c, v.CaRef); err == nil {
			return "", fmt.Errorf("CA %s already has a CRL; import it with id %q", v.CaRef, v.CaRef)
		}
		// A rejected set saves nothing, so return no ID.
		if err := setCrl(ctx, c, v.CaRef, v); err != nil {
			return "", err
		}
		return v.CaRef, nil
	},
	Read: readCrl,
	Update: func(ctx context.Context, c opnsense.Client, id string, v *trust.Crl) error {
		return setCrl(ctx, c, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		res, err := c.Trust().CrlDel(ctx, id)
		if err != nil {
			return err
		}
		if res.Status != "deleted" {
			return fmt.Errorf("deleting CRL of CA %s: status %q", id, res.Status)
		}
		return nil
	},
}

func readCrl(ctx context.Context, c opnsense.Client, caref string) (*trust.Crl, error) {
	res, err := c.Trust().CrlGet(ctx, caref)
	if err != nil {
		return nil, err
	}
	if res.Crl.Description == "" {
		return nil, errs.ErrNotFound
	}
	return &res.Crl, nil
}

func setCrl(ctx context.Context, c opnsense.Client, caref string, v *trust.Crl) error {
	res, err := c.Trust().CrlSet(ctx, caref, v)
	if err != nil {
		return err
	}
	if res.Status != "saved" {
		return fmt.Errorf("saving CRL of CA %s: status %q %v", caref, res.Status, res.Validations)
	}
	return nil
}
