package caddy

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/caddy"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type subdomainResourceModel struct {
	Enabled             types.Bool   `tfsdk:"enabled"`
	Domain              types.String `tfsdk:"domain"`
	Subdomain           types.String `tfsdk:"subdomain"`
	AccessList          types.String `tfsdk:"access_list"`
	BasicAuth           types.Set    `tfsdk:"basic_auth"`
	Headers             types.Set    `tfsdk:"headers"`
	Description         types.String `tfsdk:"description"`
	Dyndns              types.Bool   `tfsdk:"dyndns"`
	ACMEPassthrough     types.String `tfsdk:"acme_passthrough"`
	ClientAuthMode      types.String `tfsdk:"client_auth_mode"`
	ClientAuthTrustPool types.Set    `tfsdk:"client_auth_trust_pool"`

	Id types.String `tfsdk:"id"`
}

func subdomainResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A subdomain of a wildcard Caddy domain (Services > Caddy Web Server > Reverse Proxy > Subdomains). Requires the `os-caddy` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled":                optBool("Enable this subdomain.", true),
			"domain":                 schema.StringAttribute{MarkdownDescription: "Select a wildcard domain for this subdomain. ID of an `opnsense_caddy_domain`.", Required: true},
			"subdomain":              schema.StringAttribute{MarkdownDescription: "Enter a subdomain. For example, \"opn.example.com\" if the wildcard domain is \"*.example.com\". All subdomains use the same ports and protocols as their parent wildcard domain.", Required: true},
			"access_list":            optString("Select an Access List to restrict access to this subdomain. If unset, any local or remote client is allowed access. ID of an `opnsense_caddy_access_list`.", ""),
			"basic_auth":             optSet("Select Users to restrict access to this subdomain. Basic Auth matches after Access Lists. If unset, any user is allowed access. IDs of `opnsense_caddy_basic_auth` resources."),
			"headers":                optSet("Select response headers from the Headers menu to set, add, delete or replace on this subdomain. IDs of `opnsense_caddy_header` resources. OPNsense 26.7 and later."),
			"description":            optString("Enter a description for this subdomain.", ""),
			"dyndns":                 optBool("Enable or disable Dynamic DNS. Requires a \"DNS Provider\" in \"General Settings\". The DNS records of this subdomain will be automatically updated.", false),
			"acme_passthrough":       optString("Enter a domain name or IP address. The HTTP-01 challenge will be redirected to that destination. This enables an ACME Client behind Caddy to serve \"/.well-known/acme-challenge/\" on port 80. Caddy will reverse proxy the HTTP-01 challenge for this subdomain.", ""),
			"client_auth_mode":       optString("\"request\" - Ask clients for a certificate, but allow even if there isn't one; do not verify it. \"require\" - Require clients to present a certificate, but do not verify it. \"verify_if_given\" - Ask clients for a certificate; allow even if there isn't one, but verify it if there is. \"require_and_verify\" - Require clients to present a valid certificate that is verified. `\"\"` means require_and_verify. One of `\"\"`, `request`, `require`, `verify_if_given`.", "", stringvalidator.OneOf("", "request", "require", "verify_if_given")),
			"client_auth_trust_pool": optSet("Choose multiple CAs or self-signed certificates from \"System - Trust - Authorities\". Client Auth is activated as soon as at least one certificate has been chosen. Important: Certificate revocation lists are not evaluated. If you need granular control, provide individual self-signed certificates for each device, and unset them to block access. Though keep in mind that if no certificate is left in this field, Client Auth will be deactivated. The `ref_id`s of `opnsense_trust_ca` resources."),
			"id":                     schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the subdomain.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertSubdomainSchemaToStruct(d *subdomainResourceModel) (*caddy.Subdomain, error) {
	return &caddy.Subdomain{
		Enabled:             tools.BoolToString(d.Enabled.ValueBool()),
		Domain:              api.SelectedMap(d.Domain.ValueString()),
		FromDomain:          d.Subdomain.ValueString(),
		AccessList:          api.SelectedMap(d.AccessList.ValueString()),
		BasicAuth:           api.SelectedMapList(tools.SetToStringSlice(d.BasicAuth)),
		Headers:             api.SelectedMapList(tools.SetToStringSlice(d.Headers)),
		Description:         d.Description.ValueString(),
		DynDns:              tools.BoolToString(d.Dyndns.ValueBool()),
		AcmePassthrough:     d.ACMEPassthrough.ValueString(),
		ClientAuthMode:      api.SelectedMap(d.ClientAuthMode.ValueString()),
		ClientAuthTrustPool: api.SelectedMapList(tools.SetToStringSlice(d.ClientAuthTrustPool)),
	}, nil
}

func convertSubdomainStructToSchema(d *caddy.Subdomain) (*subdomainResourceModel, error) {
	return &subdomainResourceModel{
		Enabled:             types.BoolValue(tools.StringToBool(d.Enabled)),
		Domain:              types.StringValue(d.Domain.String()),
		Subdomain:           types.StringValue(d.FromDomain),
		AccessList:          types.StringValue(d.AccessList.String()),
		BasicAuth:           tools.StringSliceToSet(d.BasicAuth),
		Headers:             tools.StringSliceToSet(d.Headers),
		Description:         types.StringValue(d.Description),
		Dyndns:              types.BoolValue(tools.StringToBool(d.DynDns)),
		ACMEPassthrough:     types.StringValue(d.AcmePassthrough),
		ClientAuthMode:      types.StringValue(d.ClientAuthMode.String()),
		ClientAuthTrustPool: tools.StringSliceToSet(d.ClientAuthTrustPool),
	}, nil
}
