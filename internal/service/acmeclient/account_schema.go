package acmeclient

import (
	"github.com/browningluke/opnsense-go/pkg/acmeclient"
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type accountResourceModel struct {
	Enabled     types.Bool   `tfsdk:"enabled"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Email       types.String `tfsdk:"email"`
	CA          types.String `tfsdk:"ca"`
	CustomCA    types.String `tfsdk:"custom_ca"`
	EabKid      types.String `tfsdk:"eab_kid"`
	EabHmac     types.String `tfsdk:"eab_hmac"`
	Key         types.String `tfsdk:"key"`
	StatusCode  types.Int64  `tfsdk:"status_code"`

	Id types.String `tfsdk:"id"`
}

func accountResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "An ACME CA account (Services > ACME Client > Accounts). Requires the `os-acme-client` plugin. OPNsense registers the account with the CA the first time a certificate that uses it is issued, then stores the account key in `key`. The CA settings must not be changed after registration.",
		Attributes: map[string]schema.Attribute{
			"enabled":     optBool("Enable this account.", true),
			"name":        schema.StringAttribute{MarkdownDescription: "Name to identify this account.", Required: true},
			"description": optString("Description for this account.", ""),
			"email":       optString("Optional e-mail address for this account.", ""),
			"ca": optString("The ACME CA that should be used for this account and all associated certificates. Note that some of them offer paid services and may require a subscription. The `_test` values are the CAs' staging environments. One of `letsencrypt`, `letsencrypt_test`, `buypass`, `buypass_test`, `google`, `google_test`, `sslcom`, `zerossl`, `custom`.", "letsencrypt",
				stringvalidator.OneOf("letsencrypt", "letsencrypt_test", "buypass", "buypass_test", "google", "google_test", "sslcom", "zerossl", "custom")),
			"custom_ca": optString("The HTTPS URL of the custom ACME CA that should be used for this account and all associated certificates, when `ca` is `custom`. If using your own CA, make sure the Root CA is added to OPNsense's trust store.", ""),
			"eab_kid":   optString("Key Identifier. An optional value provided by the CA when using ACME External Account Binding (EAB).", ""),
			"eab_hmac":  sensitive(optString("HMAC Key. An optional value provided by the CA when using ACME External Account Binding (EAB).", "")),
			"key": schema.StringAttribute{
				MarkdownDescription: "The account's private key in PEM format. OPNsense generates it when it registers the account; set it only to move an existing registration. Unset keeps the current key.",
				Optional:            true,
				Computed:            true,
				Sensitive:           true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"status_code": computedInt("Registration status reported by OPNsense (`100` until the account is registered)."),
			"id":          idAttribute("account"),
		},
	}
}

func convertAccountSchemaToStruct(d *accountResourceModel) (*acmeclient.Account, error) {
	return &acmeclient.Account{
		Enabled:     tools.BoolToString(d.Enabled.ValueBool()),
		Name:        d.Name.ValueString(),
		Description: d.Description.ValueString(),
		Email:       d.Email.ValueString(),
		CA:          api.SelectedMap(d.CA.ValueString()),
		CustomCA:    d.CustomCA.ValueString(),
		EabKid:      d.EabKid.ValueString(),
		EabHmac:     d.EabHmac.ValueString(),
		Key:         d.Key.ValueString(),
	}, nil
}

func convertAccountStructToSchema(d *acmeclient.Account) (*accountResourceModel, error) {
	return &accountResourceModel{
		Enabled:     types.BoolValue(tools.StringToBool(d.Enabled)),
		Name:        types.StringValue(d.Name),
		Description: types.StringValue(d.Description),
		Email:       types.StringValue(d.Email),
		CA:          types.StringValue(d.CA.String()),
		CustomCA:    types.StringValue(d.CustomCA),
		EabKid:      types.StringValue(d.EabKid),
		EabHmac:     types.StringValue(d.EabHmac),
		Key:         types.StringValue(d.Key),
		StatusCode:  types.Int64Value(tools.StringToInt64(d.StatusCode)),
	}, nil
}
