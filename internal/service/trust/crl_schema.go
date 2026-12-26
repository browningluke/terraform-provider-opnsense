package trust

import (
	"slices"
	"strconv"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/trust"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type crlResourceModel struct {
	Id                  types.String `tfsdk:"id"`
	CaRef               types.String `tfsdk:"caref"`
	Description         types.String `tfsdk:"description"`
	Text                types.String `tfsdk:"text"`
	Lifetime            types.Int64  `tfsdk:"lifetime"`
	Serial              types.Int64  `tfsdk:"serial"`
	RevokedCertificates types.Map    `tfsdk:"revoked_certificates"`
}

// crlReasons are the CRL reason names (RFC 5280) by OPNsense reason code,
// the N in its revoked_reason_N fields.
var crlReasons = []string{
	"unspecified", "keyCompromise", "cACompromise", "affiliationChanged",
	"superseded", "cessationOfOperation", "certificateHold",
}

func crlReasonFields(c *trust.Crl) []*api.SelectedMapList {
	return []*api.SelectedMapList{
		&c.RevokedReason0, &c.RevokedReason1, &c.RevokedReason2, &c.RevokedReason3,
		&c.RevokedReason4, &c.RevokedReason5, &c.RevokedReason6,
	}
}

func crlResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Manages the certificate revocation list (CRL) of a Certificate Authority in the OPNsense Trust store. A CA has at most one CRL, so the resource ID is the CA's `ref_id`. Without `text`, OPNsense signs the CRL with the CA's private key and re-signs it, incrementing `serial`, on every change.",

		Version: 1,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Reference ID of the Certificate Authority (same as `caref`).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"caref": schema.StringAttribute{
				MarkdownDescription: "Reference ID (`ref_id`) of the Certificate Authority this CRL belongs to.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Description of the CRL.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 255),
				},
			},
			"text": schema.StringAttribute{
				MarkdownDescription: "PEM-encoded CRL to import (OPNsense method `Import existing`). Leave unset to have OPNsense create and sign the CRL from `revoked_certificates` (method `Internal`).",
				Optional:            true,
			},
			"lifetime": schema.Int64Attribute{
				MarkdownDescription: "Lifetime of a signed CRL in days, which sets its next update date. A lifetime ending after 2049 gives a CRL with no expiry (next update 9999-12-31). Defaults to `9999`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(9999),
			},
			"serial": schema.Int64Attribute{
				MarkdownDescription: "CRL number. OPNsense increments it each time the CRL is saved.",
				Computed:            true,
			},
			"revoked_certificates": schema.MapAttribute{
				MarkdownDescription: "Certificates to revoke, as a map of certificate `ref_id` to revocation reason: `unspecified`, `keyCompromise`, `cACompromise`, `affiliationChanged`, `superseded`, `cessationOfOperation` or `certificateHold`. Not used with `text`. Defaults to `{}`.",
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				Default:             mapdefault.StaticValue(types.MapValueMust(types.StringType, map[string]attr.Value{})),
				Validators: []validator.Map{
					mapvalidator.ValueStringsAre(stringvalidator.OneOf(crlReasons...)),
					mapvalidator.ConflictsWith(path.MatchRoot("text")),
				},
			},
		},
	}
}

func convertCrlSchemaToStruct(d *crlResourceModel) (*trust.Crl, error) {
	c := &trust.Crl{
		CaRef:       d.CaRef.ValueString(),
		Description: d.Description.ValueString(),
		Method:      api.SelectedMap("internal"),
		Lifetime:    tools.Int64ToString(d.Lifetime.ValueInt64()),
	}
	if !d.Text.IsNull() {
		c.Method = api.SelectedMap("existing")
		c.Text = d.Text.ValueString()
	}
	fields := crlReasonFields(c)
	for ref, reason := range d.RevokedCertificates.Elements() {
		i := slices.Index(crlReasons, reason.(types.String).ValueString())
		*fields[i] = append(*fields[i], ref)
	}
	return c, nil
}

func convertCrlStructToSchema(c *trust.Crl) (*crlResourceModel, error) {
	revoked := map[string]attr.Value{}
	for i, refs := range crlReasonFields(c) {
		for _, ref := range *refs {
			revoked[ref] = types.StringValue(crlReasons[i])
		}
	}
	serial, _ := strconv.ParseInt(c.Serial, 10, 64)
	m := &crlResourceModel{
		Id:                  types.StringValue(c.CaRef),
		CaRef:               types.StringValue(c.CaRef),
		Description:         types.StringValue(c.Description),
		Text:                types.StringNull(),
		Lifetime:            types.Int64Value(tools.StringToInt64(c.Lifetime)),
		Serial:              types.Int64Value(serial),
		RevokedCertificates: types.MapValueMust(types.StringType, revoked),
	}
	// An internal CRL's text is regenerated on every save; only an imported one is configuration.
	if c.Method == "existing" {
		m.Text = types.StringValue(c.Text)
	}
	return m, nil
}
