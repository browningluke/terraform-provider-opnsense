package trust

import (
	"slices"
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Each reason maps to OPNsense's revoked_reason_<code> field, and back.
func TestConvertCrlRevokedCertificatesRoundTrip(t *testing.T) {
	in := &crlResourceModel{
		CaRef:       types.StringValue("ca1"),
		Description: types.StringValue("crl"),
		Text:        types.StringNull(),
		Lifetime:    types.Int64Value(30),
		RevokedCertificates: types.MapValueMust(types.StringType, map[string]attr.Value{
			"c0": types.StringValue("unspecified"),
			"c1": types.StringValue("keyCompromise"),
			"c6": types.StringValue("certificateHold"),
			"c7": types.StringValue("certificateHold"),
		}),
	}
	c, err := convertCrlSchemaToStruct(in)
	if err != nil {
		t.Fatal(err)
	}
	if c.Method != "internal" || c.Lifetime != "30" ||
		!slices.Equal(c.RevokedReason0, api.SelectedMapList{"c0"}) ||
		!slices.Equal(c.RevokedReason1, api.SelectedMapList{"c1"}) ||
		len(c.RevokedReason4) != 0 || len(c.RevokedReason6) != 2 {
		t.Fatalf("struct = %+v", c)
	}

	c.Serial = "3"
	out, err := convertCrlStructToSchema(c)
	if err != nil {
		t.Fatal(err)
	}
	if !out.RevokedCertificates.Equal(in.RevokedCertificates) || out.Id.ValueString() != "ca1" ||
		out.Serial.ValueInt64() != 3 || !out.Text.IsNull() {
		t.Fatalf("model = %+v", out)
	}
}

// A CRL given as text is imported (method existing) and its text read back.
func TestConvertCrlText(t *testing.T) {
	c, err := convertCrlSchemaToStruct(&crlResourceModel{
		Text:                types.StringValue("pem"),
		RevokedCertificates: types.MapValueMust(types.StringType, map[string]attr.Value{}),
	})
	if err != nil {
		t.Fatal(err)
	}
	if c.Method != "existing" || c.Text != "pem" {
		t.Fatalf("struct = %+v", c)
	}
	out, _ := convertCrlStructToSchema(c)
	if out.Text.ValueString() != "pem" {
		t.Fatalf("text = %s", out.Text)
	}
}
