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

// domainProtocolValues maps the Terraform value to the option key OPNsense stores.
var domainProtocolValues = map[string]string{"https": "0", "http": "1"}

type domainResourceModel struct {
	Enabled                    types.Bool   `tfsdk:"enabled"`
	Domain                     types.String `tfsdk:"domain"`
	Port                       types.Int64  `tfsdk:"port"`
	AccessList                 types.String `tfsdk:"access_list"`
	BasicAuth                  types.Set    `tfsdk:"basic_auth"`
	Description                types.String `tfsdk:"description"`
	Headers                    types.Set    `tfsdk:"headers"`
	DNSChallenge               types.Bool   `tfsdk:"dns_challenge"`
	DNSChallengeOverrideDomain types.String `tfsdk:"dns_challenge_override_domain"`
	Certificate                types.String `tfsdk:"certificate"`
	AccessLog                  types.Bool   `tfsdk:"access_log"`
	Dyndns                     types.Bool   `tfsdk:"dyndns"`
	ACMEPassthrough            types.String `tfsdk:"acme_passthrough"`
	Protocol                   types.String `tfsdk:"protocol"`
	ClientAuthMode             types.String `tfsdk:"client_auth_mode"`
	ClientAuthTrustPool        types.Set    `tfsdk:"client_auth_trust_pool"`

	Id types.String `tfsdk:"id"`
}

func domainResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A Caddy reverse proxy domain (Services > Caddy Web Server > Reverse Proxy > Domains). Requires the `os-caddy` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled":                       optBool("Enable this domain.", true),
			"domain":                        schema.StringAttribute{MarkdownDescription: "Enter a domain name. For a base domain, use \"example.com\" or \"opn.example.com\". For a wildcard domain, use \"*.example.com\". Using a wildcard domain with subdomains requires a \"DNS Provider\" and the \"DNS-01 Challenge\" or a custom certificate.", Required: true},
			"port":                          optInt("Leave empty to use ports 80 and 443 with automatic redirection from HTTP to HTTPS or choose a custom port. Don't forget to allow these ports with a Firewall rule. If the default ports have been changed in \"General Settings\", leaving this empty will use the chosen alternative ports instead."),
			"access_list":                   optString("Select an Access List to restrict access to this domain. If unset, any local or remote client is allowed access. ID of an `opnsense_caddy_access_list`.", ""),
			"basic_auth":                    optSet("Select Users to restrict access to this domain. Basic Auth matches after Access Lists. If unset, any user is allowed access. IDs of `opnsense_caddy_basic_auth` resources."),
			"description":                   optString("Enter a description for this domain.", ""),
			"headers":                       optSet("Select response headers from the Headers menu to set, add, delete or replace on this domain. IDs of `opnsense_caddy_header` resources. OPNsense 26.7 and later."),
			"dns_challenge":                 optBool("Enable the DNS-01 Challenge for this domain. Requires a \"DNS Provider\" in \"General Settings\". This is only needed for wildcard domains, or when the default challenges can not be used due to restrictive firewall policies.", false),
			"dns_challenge_override_domain": optString("If using CNAME delegation for DNS-01 challenges, enter the target domain here. The DNS provider will manage TXT records at '_acme-challenge.targetdomain' instead of the certificate domain. Your configured DNS Provider must have write access to this target domain. For wildcard certificates, ensure the CNAME delegation covers the _acme-challenge label. This enables least-privilege setups or can be used as a workaround when the primary DNS provider lacks an API. Leave empty if your DNS Provider has a dedicated field for this.", ""),
			"certificate":                   optString("Choose \"Auto HTTPS\" to get automatic \"Let's Encrypt\" or \"ZeroSSL\" certificates; no additional plugin required. Alternatively, choose a custom certificate from \"System - Trust - Certificates\" for this domain, e.g., certificates managed by the optional os-acme-client plugin. The `ref_id` of an `opnsense_trust_cert`.", ""),
			"access_log":                    optBool("Enable HTTP request logging for this domain and its subdomains. This option is mostly used for troubleshooting. It will log every single request.", false),
			"dyndns":                        optBool("Enable or disable Dynamic DNS. Requires a \"DNS Provider\" in \"General Settings\". The DNS records of this domain will be automatically updated. A wildcard domain will create a \"*.example.com\" record. A base domain will create a \"example.com\" or \"opn.example.com\" record. Some providers need subdomains to set records for domains like \"opn.example.com\"; in that case use the checkbox in the subdomains tab.", false),
			"acme_passthrough":              optString("Enter a domain name or IP address. The HTTP-01 challenge will be redirected to that destination. This enables an ACME Client behind Caddy to serve \"/.well-known/acme-challenge/\" on port 80. Caddy will reverse proxy the HTTP-01 challenge for this domain, and will still issue a certificate using the TLS-ALPN-01 challenge or DNS-01 challenge for itself. This option can be used for High Availability when using Caddy with a master and backup OPNsense.", ""),
			"protocol":                      optString("When choosing HTTP, automatic certificate management will be disabled and all traffic to and from this domain will be unencrypted. One of `https`, `http`.", "https", stringvalidator.OneOf("https", "http")),
			"client_auth_mode":              optString("\"request\" - Ask clients for a certificate, but allow even if there isn't one; do not verify it. \"require\" - Require clients to present a certificate, but do not verify it. \"verify_if_given\" - Ask clients for a certificate; allow even if there isn't one, but verify it if there is. \"require_and_verify\" - Require clients to present a valid certificate that is verified. `\"\"` means require_and_verify. One of `\"\"`, `request`, `require`, `verify_if_given`.", "", stringvalidator.OneOf("", "request", "require", "verify_if_given")),
			"client_auth_trust_pool":        optSet("Choose multiple CAs or self-signed certificates from \"System - Trust - Authorities\". Client Auth is activated as soon as at least one certificate has been chosen. Important: Certificate revocation lists are not evaluated. If you need granular control, provide individual self-signed certificates for each device, and unset them to block access. Though keep in mind that if no certificate is left in this field, Client Auth will be deactivated. The `ref_id`s of `opnsense_trust_ca` resources."),
			"id":                            schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the domain.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertDomainSchemaToStruct(d *domainResourceModel) (*caddy.ReverseProxy, error) {
	return &caddy.ReverseProxy{
		Enabled:                    tools.BoolToString(d.Enabled.ValueBool()),
		FromDomain:                 d.Domain.ValueString(),
		FromPort:                   intOrEmpty(d.Port),
		AccessList:                 api.SelectedMap(d.AccessList.ValueString()),
		BasicAuth:                  api.SelectedMapList(tools.SetToStringSlice(d.BasicAuth)),
		Description:                d.Description.ValueString(),
		Headers:                    api.SelectedMapList(tools.SetToStringSlice(d.Headers)),
		DnsChallenge:               tools.BoolToString(d.DNSChallenge.ValueBool()),
		DnsChallengeOverrideDomain: d.DNSChallengeOverrideDomain.ValueString(),
		CustomCertificate:          api.SelectedMap(d.Certificate.ValueString()),
		AccessLog:                  tools.BoolToString(d.AccessLog.ValueBool()),
		DynDns:                     tools.BoolToString(d.Dyndns.ValueBool()),
		AcmePassthrough:            d.ACMEPassthrough.ValueString(),
		DisableTls:                 api.SelectedMap(toWire(domainProtocolValues, d.Protocol.ValueString())),
		ClientAuthMode:             api.SelectedMap(d.ClientAuthMode.ValueString()),
		ClientAuthTrustPool:        api.SelectedMapList(tools.SetToStringSlice(d.ClientAuthTrustPool)),
	}, nil
}

func convertDomainStructToSchema(d *caddy.ReverseProxy) (*domainResourceModel, error) {
	return &domainResourceModel{
		Enabled:                    types.BoolValue(tools.StringToBool(d.Enabled)),
		Domain:                     types.StringValue(d.FromDomain),
		Port:                       tools.StringToInt64Null(d.FromPort),
		AccessList:                 types.StringValue(d.AccessList.String()),
		BasicAuth:                  tools.StringSliceToSet(d.BasicAuth),
		Description:                types.StringValue(d.Description),
		Headers:                    tools.StringSliceToSet(d.Headers),
		DNSChallenge:               types.BoolValue(tools.StringToBool(d.DnsChallenge)),
		DNSChallengeOverrideDomain: types.StringValue(d.DnsChallengeOverrideDomain),
		Certificate:                types.StringValue(d.CustomCertificate.String()),
		AccessLog:                  types.BoolValue(tools.StringToBool(d.AccessLog)),
		Dyndns:                     types.BoolValue(tools.StringToBool(d.DynDns)),
		ACMEPassthrough:            types.StringValue(d.AcmePassthrough),
		Protocol:                   types.StringValue(fromWire(domainProtocolValues, d.DisableTls.String())),
		ClientAuthMode:             types.StringValue(d.ClientAuthMode.String()),
		ClientAuthTrustPool:        tools.StringSliceToSet(d.ClientAuthTrustPool),
	}, nil
}
