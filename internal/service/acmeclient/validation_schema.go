package acmeclient

import (
	"strings"

	"github.com/browningluke/opnsense-go/pkg/acmeclient"
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type validationResourceModel struct {
	Enabled                  types.Bool   `tfsdk:"enabled"`
	Name                     types.String `tfsdk:"name"`
	Description              types.String `tfsdk:"description"`
	Method                   types.String `tfsdk:"method"`
	HTTPService              types.String `tfsdk:"http_service"`
	HTTPOpnAutodiscovery     types.Bool   `tfsdk:"http_opn_autodiscovery"`
	HTTPOpnInterface         types.String `tfsdk:"http_opn_interface"`
	HTTPOpnIPAddresses       types.Set    `tfsdk:"http_opn_ipaddresses"`
	HTTPHAProxyInject        types.Bool   `tfsdk:"http_haproxy_inject"`
	HTTPHAProxyFrontends     types.Set    `tfsdk:"http_haproxy_frontends"`
	TLSALPNAcmeAutodiscovery types.Bool   `tfsdk:"tlsalpn_acme_autodiscovery"`
	TLSALPNAcmeInterface     types.String `tfsdk:"tlsalpn_acme_interface"`
	TLSALPNAcmeIPAddresses   types.Set    `tfsdk:"tlsalpn_acme_ipaddresses"`
	DNSService               types.String `tfsdk:"dns_service"`
	DNSSleep                 types.Int64  `tfsdk:"dns_sleep"`
	DNSParameters            types.Map    `tfsdk:"dns_parameters"`

	Id types.String `tfsdk:"id"`
}

// isDNSParameter reports whether an OPNsense validation field belongs to one DNS API.
func isDNSParameter(k string) bool {
	return strings.HasPrefix(k, "dns_") && k != "dns_service" && k != "dns_sleep"
}

const autodiscoveryHelp = "The FQDNs used in your certificate must currently point to an official IP address. Choose this option to let OPNsense try to auto-discover these IP addresses. This will lead to a short downtime of the service that is normally used with this IP address. This will ONLY work if the official IP addresses are LOCALLY configured on your OPNsense firewall."

func validationResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "An ACME challenge type (Services > ACME Client > Challenge Types), which tells OPNsense how to prove control of a domain. Requires the `os-acme-client` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled":     optBool("Enable this validation.", true),
			"name":        schema.StringAttribute{MarkdownDescription: "Name to identify this validation.", Required: true},
			"description": optString("Description for this validation.", ""),
			"method":      optString("Set the ACME challenge type. One of `http01`, `dns01`, `tlsalpn01`.", "dns01", stringvalidator.OneOf("http01", "dns01", "tlsalpn01")),
			"http_service": optString("HTTP-01: the service that answers the challenge. One of `opnsense` (the built-in web server), `haproxy`.", "opnsense",
				stringvalidator.OneOf("opnsense", "haproxy")),
			"http_opn_autodiscovery":     optBool("HTTP-01 with `opnsense`: "+autodiscoveryHelp, true),
			"http_opn_interface":         optString("HTTP-01 with `opnsense`: the interface where the certificate's IP address is configured, when auto-discovery is off. OPNsense will automatically create a temporary port forward to allow the ACME validation to succeed.", ""),
			"http_opn_ipaddresses":       optSet("HTTP-01 with `opnsense`: all official IP addresses the certificate's FQDNs point to, when auto-discovery is off. OPNsense will automatically create a temporary port forward to allow the ACME validation to succeed."),
			"http_haproxy_inject":        optBool("HTTP-01 with `haproxy`: automatically inject config into the local HAProxy instance to let it serve acme challenges without service interruption.", true),
			"http_haproxy_frontends":     optSet("HTTP-01 with `haproxy`: UUIDs of the local HAProxy frontends. They will automatically be configured to redirect acme challenges to the internal acme client."),
			"tlsalpn_acme_autodiscovery": optBool("TLS-ALPN-01: "+autodiscoveryHelp, true),
			"tlsalpn_acme_interface":     optString("TLS-ALPN-01: the interface where the certificate's IP address is configured, when auto-discovery is off.", ""),
			"tlsalpn_acme_ipaddresses":   optSet("TLS-ALPN-01: all official IP addresses the certificate's FQDNs point to, when auto-discovery is off."),
			"dns_service":                optString("DNS-01: the acme.sh DNS API script, for example `dns_cf` for Cloudflare. See OPNsense's DNS Service list or the acme.sh dnsapi documentation for the names.", "dns_freedns"),
			"dns_sleep":                  optInt("DNS-01: the time in seconds to wait for all the TXT records to take effect after adding them to the DNS API. `0` makes the ACME client check public DNS services every 10 seconds for up to 20 minutes. If set to a non-zero value, a fixed DNS sleep time will be used and the local DNS servers will be queried instead.", 0),
			"dns_parameters":             parametersAttribute("DNS-01: the settings of the selected DNS API, keyed by their OPNsense field name, for example `{ dns_cf_token = \"...\", dns_cf_account_id = \"...\" }` for `dns_cf`. Field names start with `dns_` and are listed in the plugin's model (`AcmeClient.xml`) and in the browser's form data. The API returns these values in plain text, so the map is sensitive."),
			"id":                         idAttribute("validation"),
		},
	}
}

func convertValidationSchemaToStruct(d *validationResourceModel) (*acmeclient.Validation, error) {
	v := &acmeclient.Validation{
		Enabled:                  tools.BoolToString(d.Enabled.ValueBool()),
		Name:                     d.Name.ValueString(),
		Description:              d.Description.ValueString(),
		Method:                   api.SelectedMap(d.Method.ValueString()),
		HttpService:              api.SelectedMap(d.HTTPService.ValueString()),
		HttpOpnAutodiscovery:     tools.BoolToString(d.HTTPOpnAutodiscovery.ValueBool()),
		HttpOpnInterface:         api.SelectedMap(d.HTTPOpnInterface.ValueString()),
		HttpOpnIpaddresses:       api.SelectedMapList(tools.SetToStringSlice(d.HTTPOpnIPAddresses)),
		HttpHaproxyInject:        tools.BoolToString(d.HTTPHAProxyInject.ValueBool()),
		HttpHaproxyFrontends:     api.SelectedMapList(tools.SetToStringSlice(d.HTTPHAProxyFrontends)),
		TlsalpnService:           "acme", // the only option
		TlsalpnAcmeAutodiscovery: tools.BoolToString(d.TLSALPNAcmeAutodiscovery.ValueBool()),
		TlsalpnAcmeInterface:     api.SelectedMap(d.TLSALPNAcmeInterface.ValueString()),
		TlsalpnAcmeIpaddresses:   api.SelectedMapList(tools.SetToStringSlice(d.TLSALPNAcmeIPAddresses)),
		DnsService:               api.SelectedMap(d.DNSService.ValueString()),
		DnsSleep:                 tools.Int64ToString(d.DNSSleep.ValueInt64()),
	}
	return v, setParameters(d.DNSParameters, v, isDNSParameter)
}

func convertValidationStructToSchema(d *acmeclient.Validation) (*validationResourceModel, error) {
	return &validationResourceModel{
		Enabled:                  types.BoolValue(tools.StringToBool(d.Enabled)),
		Name:                     types.StringValue(d.Name),
		Description:              types.StringValue(d.Description),
		Method:                   types.StringValue(d.Method.String()),
		HTTPService:              types.StringValue(d.HttpService.String()),
		HTTPOpnAutodiscovery:     types.BoolValue(tools.StringToBool(d.HttpOpnAutodiscovery)),
		HTTPOpnInterface:         types.StringValue(d.HttpOpnInterface.String()),
		HTTPOpnIPAddresses:       tools.StringSliceToSet(d.HttpOpnIpaddresses),
		HTTPHAProxyInject:        types.BoolValue(tools.StringToBool(d.HttpHaproxyInject)),
		HTTPHAProxyFrontends:     tools.StringSliceToSet(d.HttpHaproxyFrontends),
		TLSALPNAcmeAutodiscovery: types.BoolValue(tools.StringToBool(d.TlsalpnAcmeAutodiscovery)),
		TLSALPNAcmeInterface:     types.StringValue(d.TlsalpnAcmeInterface.String()),
		TLSALPNAcmeIPAddresses:   tools.StringSliceToSet(d.TlsalpnAcmeIpaddresses),
		DNSService:               types.StringValue(d.DnsService.String()),
		DNSSleep:                 types.Int64Value(tools.StringToInt64(d.DnsSleep)),
		DNSParameters:            getParameters(d, isDNSParameter),
	}, nil
}
