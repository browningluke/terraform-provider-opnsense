package caddy

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/caddy"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type layer4RouteResourceModel struct {
	Enabled                               types.Bool   `tfsdk:"enabled"`
	Sequence                              types.Int64  `tfsdk:"sequence"`
	RoutingType                           types.String `tfsdk:"routing_type"`
	Protocol                              types.String `tfsdk:"protocol"`
	LocalPort                             types.Int64  `tfsdk:"local_port"`
	Domains                               types.Set    `tfsdk:"domains"`
	OpenvpnMode                           types.String `tfsdk:"openvpn_mode"`
	OpenvpnStaticKeys                     types.Set    `tfsdk:"openvpn_static_keys"`
	Matcher                               types.String `tfsdk:"matcher"`
	InvertMatcher                         types.Bool   `tfsdk:"invert_matcher"`
	UpstreamDomains                       types.List   `tfsdk:"upstream_domains"`
	TerminateTLS                          types.Bool   `tfsdk:"terminate_tls"`
	UpstreamPort                          types.Int64  `tfsdk:"upstream_port"`
	OriginateTLS                          types.String `tfsdk:"originate_tls"`
	ProxyProtocol                         types.String `tfsdk:"proxy_protocol"`
	LBPolicy                              types.String `tfsdk:"lb_policy"`
	LBTryDuration                         types.Int64  `tfsdk:"lb_try_duration"`
	LBTryInterval                         types.Int64  `tfsdk:"lb_try_interval"`
	ActiveHealthPort                      types.Int64  `tfsdk:"active_health_port"`
	ActiveHealthInterval                  types.Int64  `tfsdk:"active_health_interval"`
	ActiveHealthTimeout                   types.Int64  `tfsdk:"active_health_timeout"`
	PassiveHealthFailDuration             types.Int64  `tfsdk:"passive_health_fail_duration"`
	PassiveHealthMaxFails                 types.Int64  `tfsdk:"passive_health_max_fails"`
	PassiveHealthUnhealthyConnectionCount types.Int64  `tfsdk:"passive_health_unhealthy_connection_count"`
	RemoteIPs                             types.Set    `tfsdk:"remote_ips"`
	Description                           types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func layer4RouteResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A Caddy layer4 route (Services > Caddy Web Server > Layer4 Proxy > Layer4 Routes). Needs `enable_layer4` in `opnsense_caddy_settings` to take effect. Requires the `os-caddy` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled":                      optBool("Enable this Layer4 route.", true),
			"sequence":                     schema.Int64Attribute{MarkdownDescription: "Rules are sorted based on the sequence number, a higher number means lower priority. Rules without a sequence number will be processed first. Assigned by OPNsense when unset.", Optional: true, Computed: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}},
			"routing_type":                 optString("Choose \"listener_wrappers\" for TCP routing on the HTTP and HTTPS listeners, \"packet_conn_wrappers\" for UDP routing on the HTTP/3 listener, or \"global\" for TCP/UDP routing on a custom local port. One of `listener_wrappers`, `packet_conn_wrappers`, `global`.", "listener_wrappers", stringvalidator.OneOf("listener_wrappers", "packet_conn_wrappers", "global")),
			"protocol":                     optString("Match the received traffic on OSI Layer 4, either TCP or UDP. Choose TCP for \"listener_wrappers\", UDP for \"packet_conn_wrappers\", or either protocol for \"global\". One of `tcp`, `udp`.", "tcp", stringvalidator.OneOf("tcp", "udp")),
			"local_port":                   optInt("Choose a custom local port to listen on."),
			"domains":                      optSet("Enter one or multiple domains to route via SNI or Host Header. Wildcard domains and host wildcards are allowed, e.g. \"*.example.com\" and \"*\"."),
			"openvpn_mode":                 optString("Select the mode matching the OpenVPN Server or Client. `\"\"` means Any. One of `\"\"`, `auth_sha256_normal`, `auth_sha256_inverse`, `auth_sha512_normal`, `auth_sha512_inverse`, `crypt`, `crypt2_client`, `crypt2_server`.", "", stringvalidator.OneOf("", "auth_sha256_normal", "auth_sha256_inverse", "auth_sha512_normal", "auth_sha512_inverse", "crypt", "crypt2_client", "crypt2_server")),
			"openvpn_static_keys":          optSet("Select a Static Key to match. Multiple Static Keys are only supported for tls-crypt2_client mode. IDs of `opnsense_caddy_openvpn_static_key` resources."),
			"matcher":                      optString("Match the received traffic on OSI Layer 7. When choosing a protocol like TLS, it will be matched and routed to the upstream destination. With \"listener_wrappers\", unmatched traffic continues to the HTTP app. With \"packet_conn_wrappers\", unmatched UDP flows continue to HTTP/3. When \"Routing Type\" of the matcher is \"global\", unmatched traffic will be consumed and blocked. Choose \"ANY\" to not match on OSI Layer 7 and allow any traffic. One of `any`, `dns`, `http`, `httphost`, `openvpn`, `postgres`, `proxy_protocol`, `quic`, `quicsni`, `rdp`, `socks4`, `socks5`, `ssh`, `tls`, `tlssni`, `winbox`, `wireguard`, `xmpp`.", "tlssni", stringvalidator.OneOf("any", "dns", "http", "httphost", "openvpn", "postgres", "proxy_protocol", "quic", "quicsni", "rdp", "socks4", "socks5", "ssh", "tls", "tlssni", "winbox", "wireguard", "xmpp")),
			"invert_matcher":               optBool("Invert the sense of the matcher. E.g., if the protocol is TLS, inverting will match all traffic that is not TLS. When domains have been chosen, these will be equally inverted.", false),
			"upstream_domains":             schema.ListAttribute{MarkdownDescription: "Enter a domain name or IP address of the upstream destination. If multiple are chosen, they will be load balanced with the default random policy. Order is kept.", ElementType: types.StringType, Required: true},
			"terminate_tls":                optBool("Terminate TLS before routing to the upstream. Since this requires a certificate, ensure there is a domain configured in \"Reverse Proxy\" that matches the SNI of \"Domain\". The best matching SAN or wildcard certificate will be used automatically for this route.", false),
			"upstream_port":                schema.Int64Attribute{MarkdownDescription: "Choose a custom port for the upstream destination.", Required: true},
			"originate_tls":                optString("Setting this option will establish a new TLS connection to the upstream after it has been terminated. One of `\"\"`, `tls`, `tls_insecure_skip_verify`.", "", stringvalidator.OneOf("", "tls", "tls_insecure_skip_verify")),
			"proxy_protocol":               optString("Add the HA Proxy Protocol header. Either version 1 or 2 can be chosen. The default is off, since it is only needed when the upstream can use the Proxy Protocol header. `\"\"` means Off (default). One of `\"\"`, `v1`, `v2`.", "", stringvalidator.OneOf("", "v1", "v2")),
			"lb_policy":                    optString("lb_policy is the name of the load balancing policy, along with any options. For policies that involve hashing, the highest-random-weight (HRW) algorithm is used to ensure that a client or request with the same hash key is mapped to the same upstream, even if the list of upstreams change. `\"\"` means random. One of `\"\"`, `first`, `ip_hash`, `least_conn`, `random_choose`, `round_robin`.", "", stringvalidator.OneOf("", "first", "ip_hash", "least_conn", "random_choose", "round_robin")),
			"lb_try_duration":              optInt("lb_try_duration is a duration value that defines how long to try selecting available backends for each request if the next available host is down. Clients will wait for up to this long while the load balancer tries to find an available upstream host. A reasonable starting point might be 5s since the HTTP transport's default dial timeout is 3s, so that should allow for at least one retry if the first selected upstream cannot be reached. OPNsense 26.7 and later."),
			"lb_try_interval":              optInt("lb_try_interval is a duration value that defines how long to wait between selecting the next host from the pool. Only relevant when a request to an upstream host fails. Be aware that setting this to 0 with a non-zero lb_try_duration can cause the CPU to spin if all backends are down and latency is very low. OPNsense 26.7 and later."),
			"active_health_port":           optInt("health_port is the port to use for active health checks, if different from the upstream's port. OPNsense 26.7 and later."),
			"active_health_interval":       optInt("health_interval is a duration value that defines how often to perform active health checks. Default: 30s. OPNsense 26.7 and later."),
			"active_health_timeout":        optInt("health_timeout is a duration value that defines how long to wait for a reply before marking the backend as down. Default: 5s. OPNsense 26.7 and later."),
			"passive_health_fail_duration": optInt("fail_duration enables a passive health check when multiple destinations in \"Upstream Domain\" are set. It is a value that defines how long to remember a failed request. A duration of 1 or more seconds enables passive health checking. A reasonable starting point might be 30s to balance error rates with responsiveness when bringing an unhealthy upstream back online."),
			"passive_health_max_fails":     optInt("max_fails is the maximum number of failed requests within fail_duration that are needed before considering an upstream to be down."),
			"passive_health_unhealthy_connection_count": optInt("unhealthy_connection_count is the permissible number of simultaneous connections to a backend before marking it as down. In other words, if a particular backend is currently handling this many connections, then it is considered \"overloaded\" and other backends will be preferred instead. OPNsense 26.7 and later."),
			"remote_ips":  optSet("Enter one or multiple IP addresses and networks. Leaving this empty will allow any remote client to connect. If populated and the remote IP address of a client matches, the connection to the \"Upstream Domain\" is allowed, otherwise the connection is dropped. Due to restrictions with this matcher, this list can not be inverted."),
			"description": optString("Enter a description for this Layer4 route.", ""),
			"id":          schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the layer4 route.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertLayer4RouteSchemaToStruct(d *layer4RouteResourceModel) (*caddy.Layer4, error) {
	return &caddy.Layer4{
		Enabled:                               tools.BoolToString(d.Enabled.ValueBool()),
		Sequence:                              intOrEmpty(d.Sequence),
		Type:                                  api.SelectedMap(d.RoutingType.ValueString()),
		Protocol:                              api.SelectedMap(d.Protocol.ValueString()),
		FromPort:                              intOrEmpty(d.LocalPort),
		FromDomain:                            api.SelectedMapList(tools.SetToStringSlice(d.Domains)),
		FromOpenvpnModes:                      api.SelectedMap(d.OpenvpnMode.ValueString()),
		FromOpenvpnStaticKey:                  api.SelectedMapList(tools.SetToStringSlice(d.OpenvpnStaticKeys)),
		Matchers:                              api.SelectedMap(d.Matcher.ValueString()),
		InvertMatchers:                        tools.BoolToString(d.InvertMatcher.ValueBool()),
		ToDomain:                              api.SelectedMapListOrdered(tools.ListToStringSlice(d.UpstreamDomains)),
		TerminateTls:                          tools.BoolToString(d.TerminateTLS.ValueBool()),
		ToPort:                                intOrEmpty(d.UpstreamPort),
		OriginateTls:                          api.SelectedMap(d.OriginateTLS.ValueString()),
		ProxyProtocol:                         api.SelectedMap(d.ProxyProtocol.ValueString()),
		LbPolicy:                              api.SelectedMap(d.LBPolicy.ValueString()),
		LbTryDuration:                         intOrEmpty(d.LBTryDuration),
		LbTryInterval:                         intOrEmpty(d.LBTryInterval),
		ActiveHealthPort:                      intOrEmpty(d.ActiveHealthPort),
		ActiveHealthInterval:                  intOrEmpty(d.ActiveHealthInterval),
		ActiveHealthTimeout:                   intOrEmpty(d.ActiveHealthTimeout),
		PassiveHealthFailDuration:             intOrEmpty(d.PassiveHealthFailDuration),
		PassiveHealthMaxFails:                 intOrEmpty(d.PassiveHealthMaxFails),
		PassiveHealthUnhealthyConnectionCount: intOrEmpty(d.PassiveHealthUnhealthyConnectionCount),
		RemoteIp:                              api.SelectedMapList(tools.SetToStringSlice(d.RemoteIPs)),
		Description:                           d.Description.ValueString(),
	}, nil
}

func convertLayer4RouteStructToSchema(d *caddy.Layer4) (*layer4RouteResourceModel, error) {
	return &layer4RouteResourceModel{
		Enabled:                               types.BoolValue(tools.StringToBool(d.Enabled)),
		Sequence:                              tools.StringToInt64Null(d.Sequence),
		RoutingType:                           types.StringValue(d.Type.String()),
		Protocol:                              types.StringValue(d.Protocol.String()),
		LocalPort:                             tools.StringToInt64Null(d.FromPort),
		Domains:                               tools.StringSliceToSet(d.FromDomain),
		OpenvpnMode:                           types.StringValue(d.FromOpenvpnModes.String()),
		OpenvpnStaticKeys:                     tools.StringSliceToSet(d.FromOpenvpnStaticKey),
		Matcher:                               types.StringValue(d.Matchers.String()),
		InvertMatcher:                         types.BoolValue(tools.StringToBool(d.InvertMatchers)),
		UpstreamDomains:                       tools.StringSliceToList(d.ToDomain),
		TerminateTLS:                          types.BoolValue(tools.StringToBool(d.TerminateTls)),
		UpstreamPort:                          tools.StringToInt64Null(d.ToPort),
		OriginateTLS:                          types.StringValue(d.OriginateTls.String()),
		ProxyProtocol:                         types.StringValue(d.ProxyProtocol.String()),
		LBPolicy:                              types.StringValue(d.LbPolicy.String()),
		LBTryDuration:                         tools.StringToInt64Null(d.LbTryDuration),
		LBTryInterval:                         tools.StringToInt64Null(d.LbTryInterval),
		ActiveHealthPort:                      tools.StringToInt64Null(d.ActiveHealthPort),
		ActiveHealthInterval:                  tools.StringToInt64Null(d.ActiveHealthInterval),
		ActiveHealthTimeout:                   tools.StringToInt64Null(d.ActiveHealthTimeout),
		PassiveHealthFailDuration:             tools.StringToInt64Null(d.PassiveHealthFailDuration),
		PassiveHealthMaxFails:                 tools.StringToInt64Null(d.PassiveHealthMaxFails),
		PassiveHealthUnhealthyConnectionCount: tools.StringToInt64Null(d.PassiveHealthUnhealthyConnectionCount),
		RemoteIPs:                             tools.StringSliceToSet(d.RemoteIp),
		Description:                           types.StringValue(d.Description),
	}, nil
}
