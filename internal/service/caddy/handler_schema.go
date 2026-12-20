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

// handlerUpstreamProtocolValues maps the Terraform value to the option key OPNsense stores.
var handlerUpstreamProtocolValues = map[string]string{"http": "0", "https": "1", "h2c": "2"}

type handlerResourceModel struct {
	Enabled                            types.Bool   `tfsdk:"enabled"`
	Domain                             types.String `tfsdk:"domain"`
	Subdomain                          types.String `tfsdk:"subdomain"`
	HandleType                         types.String `tfsdk:"handle_type"`
	Path                               types.String `tfsdk:"path"`
	AccessList                         types.String `tfsdk:"access_list"`
	BasicAuth                          types.Set    `tfsdk:"basic_auth"`
	Headers                            types.Set    `tfsdk:"headers"`
	Directive                          types.String `tfsdk:"directive"`
	UpstreamDomains                    types.List   `tfsdk:"upstream_domains"`
	UpstreamPort                       types.Int64  `tfsdk:"upstream_port"`
	UpstreamPath                       types.String `tfsdk:"upstream_path"`
	ForwardAuth                        types.Bool   `tfsdk:"forward_auth"`
	UpstreamProtocol                   types.String `tfsdk:"upstream_protocol"`
	HTTPVersion                        types.String `tfsdk:"http_version"`
	HTTPKeepalive                      types.Int64  `tfsdk:"http_keepalive"`
	TLSInsecureSkipVerify              types.Bool   `tfsdk:"tls_insecure_skip_verify"`
	TLSTrustedCaCertificate            types.String `tfsdk:"tls_trusted_ca_certificate"`
	TLSServerName                      types.String `tfsdk:"tls_server_name"`
	LBPolicy                           types.String `tfsdk:"lb_policy"`
	LBRetries                          types.Int64  `tfsdk:"lb_retries"`
	LBTryDuration                      types.Int64  `tfsdk:"lb_try_duration"`
	LBTryInterval                      types.Int64  `tfsdk:"lb_try_interval"`
	PassiveHealthFailDuration          types.Int64  `tfsdk:"passive_health_fail_duration"`
	PassiveHealthMaxFails              types.Int64  `tfsdk:"passive_health_max_fails"`
	PassiveHealthUnhealthyStatus       types.String `tfsdk:"passive_health_unhealthy_status"`
	PassiveHealthUnhealthyLatency      types.Int64  `tfsdk:"passive_health_unhealthy_latency"`
	PassiveHealthUnhealthyRequestCount types.Int64  `tfsdk:"passive_health_unhealthy_request_count"`
	Description                        types.String `tfsdk:"description"`
	HealthURI                          types.String `tfsdk:"health_uri"`
	HealthUpstream                     types.String `tfsdk:"health_upstream"`
	HealthPort                         types.Int64  `tfsdk:"health_port"`
	HealthInterval                     types.Int64  `tfsdk:"health_interval"`
	HealthPasses                       types.Int64  `tfsdk:"health_passes"`
	HealthFails                        types.Int64  `tfsdk:"health_fails"`
	HealthTimeout                      types.Int64  `tfsdk:"health_timeout"`
	HealthStatus                       types.String `tfsdk:"health_status"`
	HealthBody                         types.String `tfsdk:"health_body"`
	HealthFollowRedirects              types.Bool   `tfsdk:"health_follow_redirects"`

	Id types.String `tfsdk:"id"`
}

func handlerResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A Caddy handler that routes a domain or subdomain to its upstreams (Services > Caddy Web Server > Reverse Proxy > Handlers). Requires the `os-caddy` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled":                                optBool("Enable this handler.", true),
			"domain":                                 schema.StringAttribute{MarkdownDescription: "Select a domain to handle. ID of an `opnsense_caddy_domain`.", Required: true},
			"subdomain":                              optString("Select a subdomain to handle. Make sure to additionally choose a wildcard domain as \"Domain\". Leave unset, if not using subdomains. ID of an `opnsense_caddy_subdomain`.", ""),
			"handle_type":                            optString("Choose a handling type: \"handle\" (default) will keep the path in all requests. \"handle_path\" will strip the path from all requests. One of `handle`, `handle_path`.", "handle", stringvalidator.OneOf("handle", "handle_path")),
			"path":                                   optString("Enter a path to handle. Choose a pattern like \"/*\" or \"/example/*\". Leave empty to handle any paths (recommended). Any request matching this pattern will be handled by the chosen directive.", ""),
			"access_list":                            optString("Select an Access List to restrict access to this handler. If unset, any local or remote client is allowed access. ID of an `opnsense_caddy_access_list`.", ""),
			"basic_auth":                             optSet("Select Users to restrict access to this path. If unset, any user is allowed access. IDs of `opnsense_caddy_basic_auth` resources."),
			"headers":                                optSet("Select one or multiple headers. Caddy sets \"X-Forwarded-For\", \"X-Forwarded-Proto\" and \"X-Forwarded-Host\" by default, adding them here is not needed. Setting a wrong configuration can be a security risk or break functionality. IDs of `opnsense_caddy_header` resources."),
			"directive":                              optString("Choose a handling directive: \"reverse_proxy\" will proxy all HTTP traffic to the selected upstream. \"redir\" will create a HTTP redirect. One of `reverse_proxy`, `redir`.", "reverse_proxy", stringvalidator.OneOf("reverse_proxy", "redir")),
			"upstream_domains":                       schema.ListAttribute{MarkdownDescription: "Enter a domain name or IP address of the upstream destination. If multiple are chosen, they will be load balanced with the default random policy. A health check can be activated by populating \"Upstream Fail Duration\" in advanced mode. When directive is \"redir\", only the first domain will be evaluated. Order is kept.", ElementType: types.StringType, Required: true},
			"upstream_port":                          optInt("Leave empty to use the default port or choose a custom port for the upstream destination."),
			"upstream_path":                          optString("When directive is \"reverse_proxy\", enter a path prefix like \"/guacamole\" that should be prepended to the upstream request. This is useful for destinations that have a virtual directory as their base path. When directive is \"redir\", add the path the request should be redirected to; leaving it empty will append {uri}.", ""),
			"forward_auth":                           optBool("Enable or disable Forward Auth. Requires an \"Auth Provider\" in \"General Settings\". Headers are set automatically to the standard of the chosen provider. Enabling this option will additionally generate the forward_auth directive in front of the reverse_proxy directive inside the scope of this handler.", false),
			"upstream_protocol":                      optString("Enable or disable HTTP over TLS (HTTPS) to communicate with the upstream destination. Caddy uses HTTP with the upstream destination by default. One of `http`, `https`, `h2c`.", "http", stringvalidator.OneOf("http", "https", "h2c")),
			"http_version":                           optString("The default versions are highly recommended. Choose a HTTP version for the upstream destination. HTTP/3 (HTTP over QUIC) requires HTTPS, and only establishes connections to web servers that also support HTTP/3. `\"\"` means HTTP/1.1, HTTP/2 (default). One of `\"\"`, `http1`, `http2`, `http3`.", "", stringvalidator.OneOf("", "http1", "http2", "http3")),
			"http_keepalive":                         optInt("Leave empty to use default. Keepalive is either 0 (off) or a duration value that specifies how long to keep connections open (timeout) in seconds."),
			"tls_insecure_skip_verify":               optBool("Caddy uses HTTP by default to connect to the Upstream. If the Upstream is only reachable via HTTPS, this option disables the TLS handshake verification. This makes the connection insecure and vulnerable to man-in-the-middle attacks. In private networks the risk is low, though do not use in production if possible. It is advised to either use plain HTTP, or proper TLS handling by using the options in \"Trust\".", false),
			"tls_trusted_ca_certificate":             optString("Choose a CA or self-signed certificate to trust from \"System - Trust - Authorities\". Useful if the upstream destination only accepts TLS connections and offers a self signed certificate. Adding that certificate here will allow for the encrypted connection to succeed. The `ref_id` of an `opnsense_trust_ca`.", ""),
			"tls_server_name":                        optString("Enter a hostname or IP address that matches the SAN \"Subject Alternative Name\" of the offered upstream certificate. This will change the SNI \"Server Name Indication\" of Caddy. Setting an IP address as \"Upstream Domain\", enabling \"TLS\" and selecting a \"TLS Trust Pool\", would make the SAN of the offered upstream certificate not match with the SNI of Caddy, since it will be an IP address instead of a hostname. Setting the hostname of the certificate here, fixes this issue. Please note that only SAN certificates are supported; CN \"Common Name\" will not work.", ""),
			"lb_policy":                              optString("lb_policy is the name of the load balancing policy, along with any options. For policies that involve hashing, the highest-random-weight (HRW) algorithm is used to ensure that a client or request with the same hash key is mapped to the same upstream, even if the list of upstreams change. `\"\"` means random. One of `\"\"`, `first`, `round_robin`, `least_conn`, `ip_hash`, `client_ip_hash`, `uri_hash`.", "", stringvalidator.OneOf("", "first", "round_robin", "least_conn", "ip_hash", "client_ip_hash", "uri_hash")),
			"lb_retries":                             optInt("lb_retries is how many times to retry selecting available backends for each request if the next available host is down. If lb_try_duration is also configured, then retries may stop early if the duration is reached. In other words, the retry duration takes precedence over the retry count."),
			"lb_try_duration":                        optInt("lb_try_duration is a duration value that defines how long to try selecting available backends for each request if the next available host is down. Clients will wait for up to this long while the load balancer tries to find an available upstream host. A reasonable starting point might be 5s since the HTTP transport's default dial timeout is 3s, so that should allow for at least one retry if the first selected upstream cannot be reached."),
			"lb_try_interval":                        optInt("lb_try_interval is a duration value that defines how long to wait between selecting the next host from the pool. Only relevant when a request to an upstream host fails. Be aware that setting this to 0 with a non-zero lb_try_duration can cause the CPU to spin if all backends are down and latency is very low."),
			"passive_health_fail_duration":           optInt("fail_duration enables a passive health check when multiple destinations in \"Upstream Domain\" are set. It is a value that defines how long to remember a failed request. A duration of 1 or more seconds enables passive health checking. A reasonable starting point might be 30s to balance error rates with responsiveness when bringing an unhealthy upstream back online."),
			"passive_health_max_fails":               optInt("max_fails is the maximum number of failed requests within fail_duration that are needed before considering an upstream to be down."),
			"passive_health_unhealthy_status":        optString("unhealthy_status counts a request as failed if the response comes back with one of these status codes. Can be a 3-digit status code or a status code class ending in xx, for example: 404 or 5xx.", ""),
			"passive_health_unhealthy_latency":       optInt("unhealthy_latency is a duration value in ms that counts a request as failed if it takes this long to get a response."),
			"passive_health_unhealthy_request_count": optInt("unhealthy_request_count is the permissible number of simultaneous requests to a backend before marking it as down. In other words, if a particular backend is currently handling this many requests, then it is considered \"overloaded\" and other backends will be preferred instead. This should be a reasonably large number; configuring this means that the proxy will have a limit of unhealthy_request_count × upstreams_count total simultaneous requests, and any requests after that point will result in an error due to no upstreams being available."),
			"description":                            optString("Enter a description for this handler.", ""),
			"health_uri":                             optString("health_uri is the URI path (and optional query) for active health checks.", ""),
			"health_upstream":                        optString("health_upstream is the ip:port to use for active health checks, if different from the upstream. This should be used in tandem with health_header and {http.reverse_proxy.active.target_upstream}.", ""),
			"health_port":                            optInt("health_port is the port to use for active health checks, if different from the upstream's port. Ignored if health_upstream is used."),
			"health_interval":                        optInt("health_interval is a duration value that defines how often to perform active health checks. Default: 30s."),
			"health_passes":                          optInt("health_passes is the number of consecutive health checks required before marking the backend as healthy again. Default: 1."),
			"health_fails":                           optInt("health_fails is the number of consecutive health checks required before marking the backend as unhealthy. Default: 1."),
			"health_timeout":                         optInt("health_timeout is a duration value that defines how long to wait for a reply before marking the backend as down. Default: 5s."),
			"health_status":                          optString("health_status is the HTTP status code to expect from a healthy backend. Can be a 3-digit status code, or a status code class ending in xx. For example: 200 (which is the default), or 2xx.", ""),
			"health_body":                            optString("health_body is a substring or regular expression to match on the response body of an active health check. If the backend does not return a matching body, it will be marked as down.", ""),
			"health_follow_redirects":                optBool("health_follow_redirects will cause the health check to follow redirects provided by upstream. By default, a redirect response would cause the health check to count as a fail.", false),
			"id":                                     schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the handler.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertHandlerSchemaToStruct(d *handlerResourceModel) (*caddy.Handle, error) {
	return &caddy.Handle{
		Enabled:                            tools.BoolToString(d.Enabled.ValueBool()),
		Domain:                             api.SelectedMap(d.Domain.ValueString()),
		Subdomain:                          api.SelectedMap(d.Subdomain.ValueString()),
		HandleType:                         api.SelectedMap(d.HandleType.ValueString()),
		HandlePath:                         d.Path.ValueString(),
		AccessList:                         api.SelectedMap(d.AccessList.ValueString()),
		BasicAuth:                          api.SelectedMapList(tools.SetToStringSlice(d.BasicAuth)),
		Headers:                            api.SelectedMapList(tools.SetToStringSlice(d.Headers)),
		HandleDirective:                    api.SelectedMap(d.Directive.ValueString()),
		ToDomain:                           api.SelectedMapListOrdered(tools.ListToStringSlice(d.UpstreamDomains)),
		ToPort:                             intOrEmpty(d.UpstreamPort),
		ToPath:                             d.UpstreamPath.ValueString(),
		ForwardAuth:                        tools.BoolToString(d.ForwardAuth.ValueBool()),
		HttpTls:                            api.SelectedMap(toWire(handlerUpstreamProtocolValues, d.UpstreamProtocol.ValueString())),
		HttpVersion:                        api.SelectedMap(d.HTTPVersion.ValueString()),
		HttpKeepalive:                      intOrEmpty(d.HTTPKeepalive),
		HttpTlsInsecureSkipVerify:          tools.BoolToString(d.TLSInsecureSkipVerify.ValueBool()),
		HttpTlsTrustedCaCerts:              api.SelectedMap(d.TLSTrustedCaCertificate.ValueString()),
		HttpTlsServerName:                  d.TLSServerName.ValueString(),
		LbPolicy:                           api.SelectedMap(d.LBPolicy.ValueString()),
		LbRetries:                          intOrEmpty(d.LBRetries),
		LbTryDuration:                      intOrEmpty(d.LBTryDuration),
		LbTryInterval:                      intOrEmpty(d.LBTryInterval),
		PassiveHealthFailDuration:          intOrEmpty(d.PassiveHealthFailDuration),
		PassiveHealthMaxFails:              intOrEmpty(d.PassiveHealthMaxFails),
		PassiveHealthUnhealthyStatus:       d.PassiveHealthUnhealthyStatus.ValueString(),
		PassiveHealthUnhealthyLatency:      intOrEmpty(d.PassiveHealthUnhealthyLatency),
		PassiveHealthUnhealthyRequestCount: intOrEmpty(d.PassiveHealthUnhealthyRequestCount),
		Description:                        d.Description.ValueString(),
		HealthUri:                          d.HealthURI.ValueString(),
		HealthUpstream:                     d.HealthUpstream.ValueString(),
		HealthPort:                         intOrEmpty(d.HealthPort),
		HealthInterval:                     intOrEmpty(d.HealthInterval),
		HealthPasses:                       intOrEmpty(d.HealthPasses),
		HealthFails:                        intOrEmpty(d.HealthFails),
		HealthTimeout:                      intOrEmpty(d.HealthTimeout),
		HealthStatus:                       d.HealthStatus.ValueString(),
		HealthBody:                         d.HealthBody.ValueString(),
		HealthFollowRedirects:              tools.BoolToString(d.HealthFollowRedirects.ValueBool()),
	}, nil
}

func convertHandlerStructToSchema(d *caddy.Handle) (*handlerResourceModel, error) {
	return &handlerResourceModel{
		Enabled:                            types.BoolValue(tools.StringToBool(d.Enabled)),
		Domain:                             types.StringValue(d.Domain.String()),
		Subdomain:                          types.StringValue(d.Subdomain.String()),
		HandleType:                         types.StringValue(d.HandleType.String()),
		Path:                               types.StringValue(d.HandlePath),
		AccessList:                         types.StringValue(d.AccessList.String()),
		BasicAuth:                          tools.StringSliceToSet(d.BasicAuth),
		Headers:                            tools.StringSliceToSet(d.Headers),
		Directive:                          types.StringValue(d.HandleDirective.String()),
		UpstreamDomains:                    tools.StringSliceToList(d.ToDomain),
		UpstreamPort:                       tools.StringToInt64Null(d.ToPort),
		UpstreamPath:                       types.StringValue(d.ToPath),
		ForwardAuth:                        types.BoolValue(tools.StringToBool(d.ForwardAuth)),
		UpstreamProtocol:                   types.StringValue(fromWire(handlerUpstreamProtocolValues, d.HttpTls.String())),
		HTTPVersion:                        types.StringValue(d.HttpVersion.String()),
		HTTPKeepalive:                      tools.StringToInt64Null(d.HttpKeepalive),
		TLSInsecureSkipVerify:              types.BoolValue(tools.StringToBool(d.HttpTlsInsecureSkipVerify)),
		TLSTrustedCaCertificate:            types.StringValue(d.HttpTlsTrustedCaCerts.String()),
		TLSServerName:                      types.StringValue(d.HttpTlsServerName),
		LBPolicy:                           types.StringValue(d.LbPolicy.String()),
		LBRetries:                          tools.StringToInt64Null(d.LbRetries),
		LBTryDuration:                      tools.StringToInt64Null(d.LbTryDuration),
		LBTryInterval:                      tools.StringToInt64Null(d.LbTryInterval),
		PassiveHealthFailDuration:          tools.StringToInt64Null(d.PassiveHealthFailDuration),
		PassiveHealthMaxFails:              tools.StringToInt64Null(d.PassiveHealthMaxFails),
		PassiveHealthUnhealthyStatus:       types.StringValue(d.PassiveHealthUnhealthyStatus),
		PassiveHealthUnhealthyLatency:      tools.StringToInt64Null(d.PassiveHealthUnhealthyLatency),
		PassiveHealthUnhealthyRequestCount: tools.StringToInt64Null(d.PassiveHealthUnhealthyRequestCount),
		Description:                        types.StringValue(d.Description),
		HealthURI:                          types.StringValue(d.HealthUri),
		HealthUpstream:                     types.StringValue(d.HealthUpstream),
		HealthPort:                         tools.StringToInt64Null(d.HealthPort),
		HealthInterval:                     tools.StringToInt64Null(d.HealthInterval),
		HealthPasses:                       tools.StringToInt64Null(d.HealthPasses),
		HealthFails:                        tools.StringToInt64Null(d.HealthFails),
		HealthTimeout:                      tools.StringToInt64Null(d.HealthTimeout),
		HealthStatus:                       types.StringValue(d.HealthStatus),
		HealthBody:                         types.StringValue(d.HealthBody),
		HealthFollowRedirects:              types.BoolValue(tools.StringToBool(d.HealthFollowRedirects)),
	}, nil
}
