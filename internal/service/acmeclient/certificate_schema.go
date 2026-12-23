package acmeclient

import (
	"github.com/browningluke/opnsense-go/pkg/acmeclient"
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type certificateResourceModel struct {
	Enabled        types.Bool   `tfsdk:"enabled"`
	Name           types.String `tfsdk:"name"`
	Description    types.String `tfsdk:"description"`
	AltNames       types.Set    `tfsdk:"alt_names"`
	Account        types.String `tfsdk:"account"`
	Validation     types.String `tfsdk:"validation"`
	KeyLength      types.String `tfsdk:"key_length"`
	OCSP           types.Bool   `tfsdk:"ocsp"`
	Profile        types.String `tfsdk:"profile"`
	Actions        types.List   `tfsdk:"actions"`
	AutoRenewal    types.Bool   `tfsdk:"auto_renewal"`
	RenewInterval  types.Int64  `tfsdk:"renew_interval"`
	AliasMode      types.String `tfsdk:"alias_mode"`
	DomainAlias    types.String `tfsdk:"domain_alias"`
	ChallengeAlias types.String `tfsdk:"challenge_alias"`
	CertRefID      types.String `tfsdk:"cert_ref_id"`
	LastUpdate     types.Int64  `tfsdk:"last_update"`
	StatusCode     types.Int64  `tfsdk:"status_code"`

	Id types.String `tfsdk:"id"`
}

func certificateResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "An ACME certificate request (Services > ACME Client > Certificates). Requires the `os-acme-client` plugin. Terraform manages the request only: creating it does not issue a certificate. OPNsense issues and renews it (cron job or the GUI's issue button) and stores the result in the trust store, referenced by `cert_ref_id`. The certificate and key rotate on every renewal, so they are not exposed here and `cert_ref_id`, `last_update` and `status_code` are read-only.",
		Attributes: map[string]schema.Attribute{
			"enabled":     optBool("Enable this certificate. When disabled, no attempts to issue or renew the certificate will be made.", true),
			"name":        schema.StringAttribute{MarkdownDescription: "Common Name (CN) and first Alt Name (subjectAltName) for this certificate.", Required: true},
			"description": optString("Description for this certificate.", ""),
			"alt_names":   optSet("Additional names that should be part of the certificate, i.e. www.example.com or mail.example.com. The certificate must be re-issued if these change after it was signed."),
			"account":     schema.StringAttribute{MarkdownDescription: "UUID of the ACME account (`opnsense_acmeclient_account`) to use for this certificate.", Required: true},
			"validation":  schema.StringAttribute{MarkdownDescription: "UUID of the challenge type (`opnsense_acmeclient_validation`) to use for this certificate.", Required: true},
			"key_length": optString("Specify the domain key length. One of `key_2048`, `key_3072`, `key_4096`, `key_ec256`, `key_ec384`.", "key_4096",
				stringvalidator.OneOf("key_2048", "key_3072", "key_4096", "key_ec256", "key_ec384")),
			"ocsp":    optBool("Generate and add OCSP Must Staple extension to the certificate. OCSP is not supported by all CAs.", false),
			"profile": optString("Optional. Specify the ACME Certificate Profile to use (e.g. \"shortlived\"). See CA documentation for available profiles.", ""),
			"actions": schema.ListAttribute{
				MarkdownDescription: "UUIDs of the automations (`opnsense_acmeclient_action`) that should be run after certificate creation and renewal, in order. Basically every application requires a quick restart to reload the updated certificate. Defaults to `[]`.",
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				Default:             listdefault.StaticValue(types.ListValueMust(types.StringType, []attr.Value{})),
			},
			"auto_renewal":   optBool("Enable automatic renewal for this certificate to prevent expiration. When disabled, the cron job will ignore this certificate.", true),
			"renew_interval": optInt("Specifies the days to renew the cert. The max value is 5000 days.", 60),
			"alias_mode": optString("Configure DNS alias mode to validate the certificate. One of `none`, `automatic`, `domain`, `challenge`.", "none",
				stringvalidator.OneOf("none", "automatic", "domain", "challenge")),
			"domain_alias":    optString("When `alias_mode` is `domain`, the domain name that should be used for certificate validation.", ""),
			"challenge_alias": optString("When `alias_mode` is `challenge`, the domain name that should be used for certificate validation.", ""),
			"cert_ref_id":     computedString("Reference (`refid`) of the issued certificate in the OPNsense trust store. Empty until the certificate has been issued."),
			"last_update":     computedInt("Time of the last issue or renewal as OPNsense stores it (a Unix timestamp), `-1` if never."),
			"status_code":     computedInt("Issue status reported by OPNsense (`100` until the certificate has been issued)."),
			"id":              idAttribute("certificate"),
		},
	}
}

func convertCertificateSchemaToStruct(d *certificateResourceModel) (*acmeclient.Certificate, error) {
	return &acmeclient.Certificate{
		Enabled:          tools.BoolToString(d.Enabled.ValueBool()),
		Name:             d.Name.ValueString(),
		Description:      d.Description.ValueString(),
		AltNames:         api.SelectedMapList(tools.SetToStringSlice(d.AltNames)),
		Account:          api.SelectedMap(d.Account.ValueString()),
		ValidationMethod: api.SelectedMap(d.Validation.ValueString()),
		KeyLength:        api.SelectedMap(d.KeyLength.ValueString()),
		Ocsp:             tools.BoolToString(d.OCSP.ValueBool()),
		Profile:          d.Profile.ValueString(),
		RestartActions:   api.SelectedMapListOrdered(tools.ListToStringSlice(d.Actions)),
		AutoRenewal:      tools.BoolToString(d.AutoRenewal.ValueBool()),
		RenewInterval:    tools.Int64ToString(d.RenewInterval.ValueInt64()),
		Aliasmode:        api.SelectedMap(d.AliasMode.ValueString()),
		Domainalias:      d.DomainAlias.ValueString(),
		Challengealias:   d.ChallengeAlias.ValueString(),
	}, nil
}

func convertCertificateStructToSchema(d *acmeclient.Certificate) (*certificateResourceModel, error) {
	return &certificateResourceModel{
		Enabled:        types.BoolValue(tools.StringToBool(d.Enabled)),
		Name:           types.StringValue(d.Name),
		Description:    types.StringValue(d.Description),
		AltNames:       tools.StringSliceToSet(d.AltNames),
		Account:        types.StringValue(d.Account.String()),
		Validation:     types.StringValue(d.ValidationMethod.String()),
		KeyLength:      types.StringValue(d.KeyLength.String()),
		OCSP:           types.BoolValue(tools.StringToBool(d.Ocsp)),
		Profile:        types.StringValue(d.Profile),
		Actions:        tools.StringSliceToList(d.RestartActions),
		AutoRenewal:    types.BoolValue(tools.StringToBool(d.AutoRenewal)),
		RenewInterval:  types.Int64Value(tools.StringToInt64(d.RenewInterval)),
		AliasMode:      types.StringValue(d.Aliasmode.String()),
		DomainAlias:    types.StringValue(d.Domainalias),
		ChallengeAlias: types.StringValue(d.Challengealias),
		CertRefID:      types.StringValue(d.CertRefId),
		LastUpdate:     types.Int64Value(tools.StringToInt64(d.LastUpdate)),
		StatusCode:     types.Int64Value(tools.StringToInt64(d.StatusCode)),
	}, nil
}
