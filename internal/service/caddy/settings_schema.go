package caddy

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/caddy"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// settingsRunAsValues maps the Terraform value to the option key OPNsense stores.
var settingsRunAsValues = map[string]string{"root": "0", "www": "1"}

// settingsAuthToProtocolValues maps the Terraform value to the option key OPNsense stores.
var settingsAuthToProtocolValues = map[string]string{"http": "0", "https": "1"}

type settingsResourceModel struct {
	Enabled                         types.Bool   `tfsdk:"enabled"`
	EnableLayer4                    types.Bool   `tfsdk:"enable_layer4"`
	StrictSniHost                   types.Bool   `tfsdk:"strict_sni_host"`
	HTTPPort                        types.Int64  `tfsdk:"http_port"`
	HTTPsPort                       types.Int64  `tfsdk:"https_port"`
	TLSEmail                        types.String `tfsdk:"tls_email"`
	TLSAutoHTTPs                    types.String `tfsdk:"tls_auto_https"`
	TLSDNSProvider                  types.String `tfsdk:"tls_dns_provider"`
	TLSDNSApiKey                    types.String `tfsdk:"tls_dns_api_key"`
	TLSDNSDisablePropagationTimeout types.Bool   `tfsdk:"tls_dns_disable_propagation_timeout"`
	TLSDNSPropagationTimeout        types.Int64  `tfsdk:"tls_dns_propagation_timeout"`
	TLSDNSPropagationDelay          types.Int64  `tfsdk:"tls_dns_propagation_delay"`
	TLSDNSPropagationResolvers      types.String `tfsdk:"tls_dns_propagation_resolvers"`
	TLSDNSEchDomain                 types.String `tfsdk:"tls_dns_ech_domain"`
	TrustedProxies                  types.String `tfsdk:"trusted_proxies"`
	ClientIPHeaders                 types.Set    `tfsdk:"client_ip_headers"`
	ProxyProtocolSources            types.Set    `tfsdk:"proxy_protocol_sources"`
	RunAs                           types.String `tfsdk:"run_as"`
	GracePeriod                     types.Int64  `tfsdk:"grace_period"`
	HTTPVersions                    types.Set    `tfsdk:"http_versions"`
	TimeoutReadBody                 types.Int64  `tfsdk:"timeout_read_body"`
	TimeoutReadHeader               types.Int64  `tfsdk:"timeout_read_header"`
	TimeoutWrite                    types.Int64  `tfsdk:"timeout_write"`
	TimeoutIDle                     types.Int64  `tfsdk:"timeout_idle"`
	LogCredentials                  types.Bool   `tfsdk:"log_credentials"`
	LogAccessJson                   types.Bool   `tfsdk:"log_access_json"`
	LogAccessJsonKeepDays           types.Int64  `tfsdk:"log_access_json_keep_days"`
	LogLevel                        types.String `tfsdk:"log_level"`
	DyndnsCheckHTTP                 types.String `tfsdk:"dyndns_check_http"`
	DyndnsCheckInterface            types.String `tfsdk:"dyndns_check_interface"`
	DyndnsCheckInterval             types.Int64  `tfsdk:"dyndns_check_interval"`
	DyndnsIPVersions                types.String `tfsdk:"dyndns_ip_versions"`
	DyndnsTtl                       types.Int64  `tfsdk:"dyndns_ttl"`
	DyndnsUpdateOnly                types.Bool   `tfsdk:"dyndns_update_only"`
	AuthProvider                    types.String `tfsdk:"auth_provider"`
	AuthToDomain                    types.String `tfsdk:"auth_to_domain"`
	AuthToPort                      types.Int64  `tfsdk:"auth_to_port"`
	AuthToProtocol                  types.String `tfsdk:"auth_to_protocol"`
	AuthToURI                       types.String `tfsdk:"auth_to_uri"`
	CopyHeaders                     types.Set    `tfsdk:"copy_headers"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Caddy general settings (Services > Caddy Web Server > General Settings). Requires the `os-caddy` plugin. This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"caddy_settings\"`); destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"enabled":                             keepBool("Enable or disable the Caddy web server."),
			"enable_layer4":                       keepBool("Enable Layer4 Proxy to stream TCP/UDP. Layer4 Proxy matches before the Reverse Proxy; both can be used concurrently."),
			"strict_sni_host":                     keepBool("Reject TLS requests with HTTP status 421 when the Host header does not match the Server Name Indication (SNI). This can prevent HTTP/2 connection coalescing from bypassing Layer4 SNI routing. OPNsense 26.7 and later."),
			"http_port":                           keepInt("If the default HTTP port is changed to e.g. 8080, then a port forward from port 80 to 8080 is necessary to issue automatic certificates with the HTTP-01 challenge and serve clients the reverse proxied resources."),
			"https_port":                          keepInt("If the default HTTPS port is changed to e.g. 8443, then a port forward from port 443 to 8443 is necessary to issue automatic certificates with the TLS-ALPN-01 challenge and serve clients the reverse proxied resources."),
			"tls_email":                           keepString("Enter the email address for certificate notifications. This is required to receive automatic certificates from \"Let's Encrypt\" and \"ZeroSSL\"."),
			"tls_auto_https":                      keepString("Select the Auto HTTPS option. \"On (default)\" creates automatic certificates using \"Let's Encrypt\" or \"ZeroSSL\". \"Off\" turns all automatic certificate requests off. `\"\"` means On (default). One of `\"\"`, `off`, `disable_redirects`, `disable_certs`, `ignore_loaded_certs`.", stringvalidator.OneOf("", "off", "disable_redirects", "disable_certs", "ignore_loaded_certs")),
			"tls_dns_provider":                    keepString("Select the DNS Provider. If you cannot find your provider here, consider using os-acme-client for the DNS-01 Challenge and os-ddclient for Dynamic DNS as alternatives. `\"\"` means None (default). One of `\"\"`, `cloudflare`.", stringvalidator.OneOf("", "cloudflare")),
			"tls_dns_api_key":                     sensitive(keepString("This is the standard field for the API Key.")),
			"tls_dns_disable_propagation_timeout": keepBool("This will disable propagation_timeout."),
			"tls_dns_propagation_timeout":         keepInt("propagation_timeout is a duration value in seconds that sets the maximum time to wait for the DNS TXT records to appear when using the DNS challenge."),
			"tls_dns_propagation_delay":           keepInt("propagation_delay is a duration value in seconds that sets how long to wait before starting DNS TXT records propagation checks when using the DNS challenge."),
			"tls_dns_propagation_resolvers":       keepString("Leave empty to use the system resolvers (default). Resolvers customizes the DNS resolvers used when performing the DNS challenge; these take precedence over system resolvers or any default ones. If set here, the resolvers will propagate to all configured certificate issuers. If the system resolvers use DNS over TLS, setting an external resolver here is required or the DNS challenge will fail."),
			"tls_dns_ech_domain":                  keepString("Enables Encrypted ClientHello (ECH) by using the specified public domain name as the plaintext server name (SNI) in TLS handshakes."),
			"trusted_proxies":                     keepString("Select an Access List to set IP ranges of Trusted Proxies. Access Lists can be added in \"Reverse Proxy - Access\". If Caddy is not the first server being connected to by clients (for example, when a \"CDN\" is in front of Caddy), configure \"Trusted Proxies\" with a list of IP ranges (CIDRs) from which incoming requests are trusted to have sent good values for these headers. Additionally, set the same Access List to the domains the Trusted Proxies connect to. ID of an `opnsense_caddy_access_list`."),
			"client_ip_headers":                   keepSet("Select one or multiple headers to extract the real client IP. Headers can be added in \"Reverse Proxy - Headers\". As example, setting \"X-Forwarded-For\" and \"Cf-Connecting-Ip\" can extract the real client IP from Cloudflare. IDs of `opnsense_caddy_header` resources."),
			"proxy_protocol_sources":              keepSet("Enter one or multiple trusted proxy source IP addresses or networks in CIDR notation. PROXY protocol headers received from these sources will be accepted and used to determine the original client connection information. Only applies when Layer 4 Proxy is enabled. OPNsense 26.7 and later."),
			"run_as":                              keepString("Run this service as \"www\" user and group, instead of \"root\". This setting increases security, but comes with the hard restriction that the well-known port range can not be used anymore. After enabling and saving this setting, the service has to be totally restarted. For this, please disable Caddy and press Apply. Afterwards enable Caddy and press Apply. This setting is reversible by following the same steps. One of `root`, `www`. With os-caddy 2.2.5, switching a running Caddy from `root` to `www` fails: the reload can't take over the root process, and later stops fail too. Disable Caddy and let it stop before changing this.", stringvalidator.OneOf("root", "www")),
			"grace_period":                        keepInt("Defines the grace period for shutting down Caddy during a reload in seconds. If clients do not finish their requests within the grace period, the server will be forcefully terminated to allow the reload to complete and free up resources. This can influence how long \"Apply\" of new configurations take, since Caddy waits for all open connections to close. If the grace period is over and Caddy is unresponsive, there will be a forced kill and service restart."),
			"http_versions":                       keepSet("Select the HTTP versions for the frontend listeners. By default, QUIC (HTTP/3) is disabled. One of `h1`, `h2`, `h3`.", setvalidator.ValueStringsAre(stringvalidator.OneOf("h1", "h2", "h3"))),
			"timeout_read_body":                   keepInt("read_body is a duration value in seconds that sets how long to allow a read from a client's upload. Setting this to a short, non-zero value can mitigate slowloris attacks, but may also affect legitimately slow clients."),
			"timeout_read_header":                 keepInt("read_header is a duration value in seconds that sets how long to allow a read from a client's request headers."),
			"timeout_write":                       keepInt("write is a duration value in seconds that sets how long to allow a write to a client. Note that setting this to a small value when serving large files may negatively affect legitimately slow clients."),
			"timeout_idle":                        keepInt("idle is a duration value in seconds that sets the maximum time to wait for the next request when keep-alives are enabled. The default value helps to avoid resource exhaustion."),
			"log_credentials":                     keepBool("Log all cookies and authorization in HTTP request logging. Use this option combined with \"HTTP Access Log\" in a \"Domain\". Enable this option only for troubleshooting."),
			"log_access_json":                     keepBool("Log HTTP access in a standard JSON logfile per domain in addition to the standard Log File. Use this option combined with \"HTTP Access Log\" in a \"Domain\". JSON logs can be found in the filesystem at \"/var/log/caddy/access/\"."),
			"log_access_json_keep_days":           keepInt("Specify how many days to keep the JSON access logs."),
			"log_level":                           keepString("Select the minimum global Log Level. \"INFO\" is the default and should not be changed without a reason, as it displays the ACME Client messages for automatic certificates. This setting does not influence the HTTP Access logs; they always use \"INFO\", which is their lowest supported Log Level. `\"\"` means INFO. One of `\"\"`, `DEBUG`, `WARN`, `ERROR`, `PANIC`, `FATAL`.", stringvalidator.OneOf("", "DEBUG", "WARN", "ERROR", "PANIC", "FATAL")),
			"dyndns_check_http":                   keepString("Enter a URL to test the current IP address of the firewall via the HTTP protocol. This is generally not needed as Caddy uses default providers to test the current IP addresses. If a custom provider is preferred, enter the \"https://\" link to an IP address testing website."),
			"dyndns_check_interface":              keepString("Select an interface to extract the current IP addresses of the firewall. This is generally not needed as Caddy uses default providers to test the current IP addresses. Depending on the specified DynDns IP Version, at most one IPv6 Global Unicast Address and one IPv4 non-RFC1918 Address will be extracted. An interface name, e.g. `wan`."),
			"dyndns_check_interval":               keepInt("Set the interval in seconds to poll for changes in the IP address. Leave empty to use system defaults."),
			"dyndns_ip_versions":                  keepString("Select the DynDns IP Version: \"IPv4+IPv6\" to set IPv4 A-Records and IPv6 AAAA-Records, \"IPv4 only\" for only A-Records, \"IPv6 only\" for only AAAA-Records. `\"\"` means IPv4+IPv6. One of `\"\"`, `ipv4`, `ipv6`.", stringvalidator.OneOf("", "ipv4", "ipv6")),
			"dyndns_ttl":                          keepInt("Set the TTL (Time to Live) for DNS records in seconds. Leave empty to use the default of an already existing TTL (when updating only) or the default of the provider API (when creating new records). If explicitly set, values should be as defined in RFC 2181 Section 8.”."),
			"dyndns_update_only":                  keepBool("If enabled, no new DNS records will be created. Only existing records will be updated. This means that the A or AAAA records need to be created manually ahead of time."),
			"auth_provider":                       keepString("Select a Forward Auth Provider. It can be added inside a \"Handler\" by enabling the \"Forward Auth\" checkbox. `\"\"` means None (default). One of `\"\"`, `authelia`, `authentik`.", stringvalidator.OneOf("", "authelia", "authentik")),
			"auth_to_domain":                      keepString("Enter the domain name or IP address of the chosen Forward Auth Provider."),
			"auth_to_port":                        keepInt("Enter the listen port of the chosen Forward Auth Provider."),
			"auth_to_protocol":                    keepString("Enable or disable HTTP over TLS (HTTPS) to communicate with the Forward Auth Provider. One of `http`, `https`.", stringvalidator.OneOf("http", "https")),
			"auth_to_uri":                         keepString("Enter the URI of the authz api endpoint."),
			"copy_headers":                        keepSet("Select headers to copy in addition to the default of the chosen provider. Headers can be added in \"Reverse Proxy - Headers\". As example, copying \"Authorization\" can pass Basic Auth credentials from the Auth Provider to the reverse proxied application. IDs of `opnsense_caddy_header` resources."),
			"id":                                  schema.StringAttribute{Computed: true, MarkdownDescription: "Always `caddy_settings`.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*caddy.General, error) {
	return &caddy.General{
		Enabled:                        tools.BoolToString(d.Enabled.ValueBool()),
		EnableLayer4:                   tools.BoolToString(d.EnableLayer4.ValueBool()),
		StrictSniHost:                  tools.BoolToString(d.StrictSniHost.ValueBool()),
		HttpPort:                       tools.Int64ToStringNegative(d.HTTPPort.ValueInt64()),
		HttpsPort:                      tools.Int64ToStringNegative(d.HTTPsPort.ValueInt64()),
		TlsEmail:                       d.TLSEmail.ValueString(),
		TlsAutoHttps:                   api.SelectedMap(d.TLSAutoHTTPs.ValueString()),
		TlsDnsProvider:                 api.SelectedMap(d.TLSDNSProvider.ValueString()),
		TlsDnsApiKey:                   d.TLSDNSApiKey.ValueString(),
		TlsDnsPropagationTimeout:       tools.BoolToString(d.TLSDNSDisablePropagationTimeout.ValueBool()),
		TlsDnsPropagationTimeoutPeriod: tools.Int64ToStringNegative(d.TLSDNSPropagationTimeout.ValueInt64()),
		TlsDnsPropagationDelay:         tools.Int64ToStringNegative(d.TLSDNSPropagationDelay.ValueInt64()),
		TlsDnsPropagationResolvers:     d.TLSDNSPropagationResolvers.ValueString(),
		TlsDnsEchDomain:                d.TLSDNSEchDomain.ValueString(),
		AccessList:                     api.SelectedMap(d.TrustedProxies.ValueString()),
		ClientIpHeaders:                api.SelectedMapList(tools.SetToStringSlice(d.ClientIPHeaders)),
		ProxyProtocolAllow:             api.SelectedMapList(tools.SetToStringSlice(d.ProxyProtocolSources)),
		DisableSuperuser:               api.SelectedMap(toWire(settingsRunAsValues, d.RunAs.ValueString())),
		GracePeriod:                    tools.Int64ToStringNegative(d.GracePeriod.ValueInt64()),
		HttpVersions:                   api.SelectedMapList(tools.SetToStringSlice(d.HTTPVersions)),
		TimeoutReadBody:                tools.Int64ToStringNegative(d.TimeoutReadBody.ValueInt64()),
		TimeoutReadHeader:              tools.Int64ToStringNegative(d.TimeoutReadHeader.ValueInt64()),
		TimeoutWrite:                   tools.Int64ToStringNegative(d.TimeoutWrite.ValueInt64()),
		TimeoutIdle:                    tools.Int64ToStringNegative(d.TimeoutIDle.ValueInt64()),
		LogCredentials:                 tools.BoolToString(d.LogCredentials.ValueBool()),
		LogAccessPlain:                 tools.BoolToString(d.LogAccessJson.ValueBool()),
		LogAccessPlainKeep:             tools.Int64ToStringNegative(d.LogAccessJsonKeepDays.ValueInt64()),
		LogLevel:                       api.SelectedMap(d.LogLevel.ValueString()),
		DynDnsSimpleHttp:               d.DyndnsCheckHTTP.ValueString(),
		DynDnsInterface:                api.SelectedMap(d.DyndnsCheckInterface.ValueString()),
		DynDnsInterval:                 tools.Int64ToStringNegative(d.DyndnsCheckInterval.ValueInt64()),
		DynDnsIpVersions:               api.SelectedMap(d.DyndnsIPVersions.ValueString()),
		DynDnsTtl:                      tools.Int64ToStringNegative(d.DyndnsTtl.ValueInt64()),
		DynDnsUpdateOnly:               tools.BoolToString(d.DyndnsUpdateOnly.ValueBool()),
		AuthProvider:                   api.SelectedMap(d.AuthProvider.ValueString()),
		AuthToDomain:                   d.AuthToDomain.ValueString(),
		AuthToPort:                     tools.Int64ToStringNegative(d.AuthToPort.ValueInt64()),
		AuthToTls:                      api.SelectedMap(toWire(settingsAuthToProtocolValues, d.AuthToProtocol.ValueString())),
		AuthToUri:                      d.AuthToURI.ValueString(),
		CopyHeaders:                    api.SelectedMapList(tools.SetToStringSlice(d.CopyHeaders)),
	}, nil
}

func convertSettingsStructToSchema(d *caddy.General) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		Enabled:                         types.BoolValue(tools.StringToBool(d.Enabled)),
		EnableLayer4:                    types.BoolValue(tools.StringToBool(d.EnableLayer4)),
		StrictSniHost:                   types.BoolValue(tools.StringToBool(d.StrictSniHost)),
		HTTPPort:                        types.Int64Value(tools.StringToInt64(d.HttpPort)),
		HTTPsPort:                       types.Int64Value(tools.StringToInt64(d.HttpsPort)),
		TLSEmail:                        types.StringValue(d.TlsEmail),
		TLSAutoHTTPs:                    types.StringValue(d.TlsAutoHttps.String()),
		TLSDNSProvider:                  types.StringValue(d.TlsDnsProvider.String()),
		TLSDNSApiKey:                    types.StringValue(d.TlsDnsApiKey),
		TLSDNSDisablePropagationTimeout: types.BoolValue(tools.StringToBool(d.TlsDnsPropagationTimeout)),
		TLSDNSPropagationTimeout:        types.Int64Value(tools.StringToInt64(d.TlsDnsPropagationTimeoutPeriod)),
		TLSDNSPropagationDelay:          types.Int64Value(tools.StringToInt64(d.TlsDnsPropagationDelay)),
		TLSDNSPropagationResolvers:      types.StringValue(d.TlsDnsPropagationResolvers),
		TLSDNSEchDomain:                 types.StringValue(d.TlsDnsEchDomain),
		TrustedProxies:                  types.StringValue(d.AccessList.String()),
		ClientIPHeaders:                 tools.StringSliceToSet(d.ClientIpHeaders),
		ProxyProtocolSources:            tools.StringSliceToSet(d.ProxyProtocolAllow),
		RunAs:                           types.StringValue(fromWire(settingsRunAsValues, d.DisableSuperuser.String())),
		GracePeriod:                     types.Int64Value(tools.StringToInt64(d.GracePeriod)),
		HTTPVersions:                    tools.StringSliceToSet(d.HttpVersions),
		TimeoutReadBody:                 types.Int64Value(tools.StringToInt64(d.TimeoutReadBody)),
		TimeoutReadHeader:               types.Int64Value(tools.StringToInt64(d.TimeoutReadHeader)),
		TimeoutWrite:                    types.Int64Value(tools.StringToInt64(d.TimeoutWrite)),
		TimeoutIDle:                     types.Int64Value(tools.StringToInt64(d.TimeoutIdle)),
		LogCredentials:                  types.BoolValue(tools.StringToBool(d.LogCredentials)),
		LogAccessJson:                   types.BoolValue(tools.StringToBool(d.LogAccessPlain)),
		LogAccessJsonKeepDays:           types.Int64Value(tools.StringToInt64(d.LogAccessPlainKeep)),
		LogLevel:                        types.StringValue(d.LogLevel.String()),
		DyndnsCheckHTTP:                 types.StringValue(d.DynDnsSimpleHttp),
		DyndnsCheckInterface:            types.StringValue(d.DynDnsInterface.String()),
		DyndnsCheckInterval:             types.Int64Value(tools.StringToInt64(d.DynDnsInterval)),
		DyndnsIPVersions:                types.StringValue(d.DynDnsIpVersions.String()),
		DyndnsTtl:                       types.Int64Value(tools.StringToInt64(d.DynDnsTtl)),
		DyndnsUpdateOnly:                types.BoolValue(tools.StringToBool(d.DynDnsUpdateOnly)),
		AuthProvider:                    types.StringValue(d.AuthProvider.String()),
		AuthToDomain:                    types.StringValue(d.AuthToDomain),
		AuthToPort:                      types.Int64Value(tools.StringToInt64(d.AuthToPort)),
		AuthToProtocol:                  types.StringValue(fromWire(settingsAuthToProtocolValues, d.AuthToTls.String())),
		AuthToURI:                       types.StringValue(d.AuthToUri),
		CopyHeaders:                     tools.StringSliceToSet(d.CopyHeaders),
		Id:                              types.StringValue(settingsID),
	}, nil
}
