package bind

import (
	"regexp"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/bind"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/defaults"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// settingsID is the fixed ID of the opnsense_bind_settings singleton.
const settingsID = "bind_settings"

var bindLogLevels = []string{"critical", "error", "warning", "notice", "info", "debug", "dynamic"}
var bindRndcAlgorithms = []string{"hmac-sha512", "hmac-sha384", "hmac-sha256", "hmac-sha224", "hmac-sha1", "hmac-md5"}

// settingsCommonModel holds the attributes shared by the resource and the
// data source.
type settingsCommonModel struct {
	Enabled            types.Bool   `tfsdk:"enabled"`
	DisableIpv6        types.Bool   `tfsdk:"disable_ipv6"`
	EnableRpz          types.Bool   `tfsdk:"enable_rpz"`
	ListenIpv4         types.Set    `tfsdk:"listen_ipv4"`
	ListenIpv6         types.Set    `tfsdk:"listen_ipv6"`
	Port               types.Int64  `tfsdk:"port"`
	QuerySource        types.String `tfsdk:"query_source"`
	QuerySourceIpv6    types.String `tfsdk:"query_source_ipv6"`
	TransferSource     types.String `tfsdk:"transfer_source"`
	TransferSourceIpv6 types.String `tfsdk:"transfer_source_ipv6"`
	Forwarders         types.Set    `tfsdk:"forwarders"`
	FilterAaaaIpv4     types.Bool   `tfsdk:"filter_aaaa_ipv4"`
	FilterAaaaIpv6     types.Bool   `tfsdk:"filter_aaaa_ipv6"`
	FilterAaaaAcl      types.Set    `tfsdk:"filter_aaaa_acl"`
	LogSize            types.Int64  `tfsdk:"log_size"`
	LogLevel           types.String `tfsdk:"log_level"`
	MaxCacheSize       types.Int64  `tfsdk:"max_cache_size"`
	Recursion          types.Set    `tfsdk:"recursion"`
	AllowTransfer      types.Set    `tfsdk:"allow_transfer"`
	AllowQuery         types.Set    `tfsdk:"allow_query"`
	DnssecValidation   types.String `tfsdk:"dnssec_validation"`
	HideHostname       types.Bool   `tfsdk:"hide_hostname"`
	HideVersion        types.Bool   `tfsdk:"hide_version"`
	DisablePrefetch    types.Bool   `tfsdk:"disable_prefetch"`
	EnableRateLimiting types.Bool   `tfsdk:"enable_rate_limiting"`
	RateLimitCount     types.Int64  `tfsdk:"rate_limit_count"`
	RateLimitExcept    types.Set    `tfsdk:"rate_limit_except"`
	RndcAlgorithm      types.String `tfsdk:"rndc_algorithm"`

	Id types.String `tfsdk:"id"`
}

// settingsResourceModel describes the resource data model.
type settingsResourceModel struct {
	settingsCommonModel

	// Write-only: never read back or stored in state.
	RndcSecretWo        types.String `tfsdk:"rndc_secret_wo"`
	RndcSecretWoVersion types.Int64  `tfsdk:"rndc_secret_wo_version"`
}

// settingsDataSourceModel describes the data source data model.
type settingsDataSourceModel struct {
	settingsCommonModel
}

func stringSetDefault(values ...string) defaults.Set {
	elems := make([]attr.Value, 0, len(values))
	for _, v := range values {
		elems = append(elems, types.StringValue(v))
	}
	return setdefault.StaticValue(types.SetValueMust(types.StringType, elems))
}

func optionalSet(description string, def defaults.Set) schema.SetAttribute {
	return schema.SetAttribute{
		MarkdownDescription: description,
		Optional:            true,
		Computed:            true,
		ElementType:         types.StringType,
		Default:             def,
	}
}

func optionalBool(description string, def bool) schema.BoolAttribute {
	d := "`false`"
	if def {
		d = "`true`"
	}
	return schema.BoolAttribute{
		MarkdownDescription: description + " Defaults to " + d + ".",
		Optional:            true,
		Computed:            true,
		Default:             booldefault.StaticBool(def),
	}
}

func settingsResourceSchema() schema.Schema {
	empty := setdefault.StaticValue(tools.EmptySetValue(types.StringType))
	return schema.Schema{
		MarkdownDescription: "Configure the global BIND settings (Services > BIND > Configuration > General). Requires the `os-bind` plugin.\n\n" +
			"The RNDC secret is write-only: set `rndc_secret_wo` together with `rndc_secret_wo_version` and bump the version to push a new secret. When it is not set, the secret on OPNsense is left unchanged.\n\n" +
			"This is a singleton resource: it cannot be created or destroyed, only imported and updated. Import it with the ID `" + settingsID + "`. Removing it from the configuration only removes it from state.",
		Version: 1,

		Attributes: map[string]schema.Attribute{
			"enabled":      optionalBool("Whether to enable the BIND daemon.", false),
			"disable_ipv6": optionalBool("When enabled, BIND runs in IPv4-only mode.", false),
			"enable_rpz":   optionalBool("Whether to enable response policy zones (used by the DNSBL blocklists).", true),
			"listen_ipv4":  optionalSet("IPv4 addresses the service listens on. Defaults to `[\"0.0.0.0\"]`.", stringSetDefault("0.0.0.0")),
			"listen_ipv6":  optionalSet("IPv6 addresses the service listens on. Defaults to `[\"::\"]`.", stringSetDefault("::")),
			"port": schema.Int64Attribute{
				MarkdownDescription: "Port the service listens on. Defaults to `53530`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(53530),
				Validators:          []validator.Int64{int64validator.Between(1, 65535)},
			},
			"query_source":         schema.StringAttribute{MarkdownDescription: "IPv4 address used as the source for outbound queries.", Optional: true},
			"query_source_ipv6":    schema.StringAttribute{MarkdownDescription: "IPv6 address used as the source for outbound queries.", Optional: true},
			"transfer_source":      schema.StringAttribute{MarkdownDescription: "IPv4 address used as the source for zone transfers.", Optional: true},
			"transfer_source_ipv6": schema.StringAttribute{MarkdownDescription: "IPv6 address used as the source for zone transfers.", Optional: true},
			"forwarders":           optionalSet("Hosts to send DNS queries to when the request is unknown. Defaults to `[]`.", empty),
			"filter_aaaa_ipv4":     optionalBool("When enabled, AAAA records are filtered for IPv4 clients. With `dnssec_validation = \"no\"` AAAA records are omitted even if they are signed.", false),
			"filter_aaaa_ipv6":     optionalBool("When enabled, AAAA records are filtered for IPv6 clients. With `dnssec_validation = \"no\"` AAAA records are omitted even if they are signed.", false),
			"filter_aaaa_acl":      optionalSet("Client addresses for which AAAA filtering is applied. Defaults to `[]`.", empty),
			"log_size": schema.Int64Attribute{
				MarkdownDescription: "Maximum size in MB of the query and blocked logs. Defaults to `5`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(5),
				Validators:          []validator.Int64{int64validator.Between(1, 1000)},
			},
			"log_level": schema.StringAttribute{
				MarkdownDescription: "General log level: `critical`, `error`, `warning`, `notice`, `info`, `debug` or `dynamic`. Defaults to `\"info\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("info"),
				Validators:          []validator.String{stringvalidator.OneOf(bindLogLevels...)},
			},
			"max_cache_size": schema.Int64Attribute{
				MarkdownDescription: "Percentage of system memory the cache may use. Defaults to `80`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(80),
				Validators:          []validator.Int64{int64validator.Between(1, 99)},
			},
			"recursion":      optionalSet("Set of `opnsense_bind_acl` IDs whose clients may resolve via this service. Defaults to `[]`.", empty),
			"allow_transfer": optionalSet("Set of `opnsense_bind_acl` IDs whose servers may retrieve zones. Defaults to `[]`.", empty),
			"allow_query":    optionalSet("Set of `opnsense_bind_acl` IDs whose clients may query this server. Defaults to `[]`.", empty),
			"dnssec_validation": schema.StringAttribute{
				MarkdownDescription: "DNSSEC validation: `no`, or `auto` to use the static trust anchor configuration of the system. Defaults to `\"no\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("no"),
				Validators:          []validator.String{stringvalidator.OneOf("no", "auto")},
			},
			"hide_hostname":        optionalBool("When enabled, the system hostname is hidden in DNS queries.", false),
			"hide_version":         optionalBool("When enabled, the BIND version is hidden in DNS queries.", false),
			"disable_prefetch":     optionalBool("When enabled, domains are not prefetched before they time out.", false),
			"enable_rate_limiting": optionalBool("Whether to enable rate limiting for DNS replies.", false),
			"rate_limit_count": schema.Int64Attribute{
				MarkdownDescription: "Replies per second allowed when rate limiting is enabled. Set to `-1` to leave unset. Defaults to `-1`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(-1),
				Validators:          []validator.Int64{int64validator.Any(int64validator.OneOf(-1), int64validator.Between(1, 1000))},
			},
			"rate_limit_except": optionalSet("Addresses excepted from rate limiting. Defaults to `[\"0.0.0.0\", \"::\"]`.", stringSetDefault("0.0.0.0", "::")),
			"rndc_algorithm": schema.StringAttribute{
				MarkdownDescription: "Authentication algorithm of the RNDC key. Changing it requires a restart of the BIND service. Defaults to `\"hmac-sha256\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("hmac-sha256"),
				Validators:          []validator.String{stringvalidator.OneOf(bindRndcAlgorithms...)},
			},
			"rndc_secret_wo": schema.StringAttribute{
				MarkdownDescription: "Base64-encoded RNDC key. Write-only: it is sent to OPNsense when `rndc_secret_wo_version` changes and never stored in state. Leave unset to keep the current secret. Changing it requires a restart of the BIND service.",
				Optional:            true,
				Sensitive:           true,
				WriteOnly:           true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^[A-Za-z0-9+/]+={0,2}$`), "must be base64 encoded"),
					stringvalidator.AlsoRequires(path.MatchRoot("rndc_secret_wo_version")),
				},
			},
			"rndc_secret_wo_version": schema.Int64Attribute{
				MarkdownDescription: "Version of `rndc_secret_wo`. Change it to send the secret to OPNsense again.",
				Optional:            true,
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Fixed identifier of the singleton, always `" + settingsID + "`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func settingsDataSourceSchema() dschema.Schema {
	b := func(d string) dschema.BoolAttribute {
		return dschema.BoolAttribute{MarkdownDescription: d, Computed: true}
	}
	i := func(d string) dschema.Int64Attribute {
		return dschema.Int64Attribute{MarkdownDescription: d, Computed: true}
	}
	s := func(d string) dschema.StringAttribute {
		return dschema.StringAttribute{MarkdownDescription: d, Computed: true}
	}
	set := func(d string) dschema.SetAttribute {
		return dschema.SetAttribute{MarkdownDescription: d, Computed: true, ElementType: types.StringType}
	}
	return dschema.Schema{
		MarkdownDescription: "Read the global BIND settings. Requires the `os-bind` plugin. The RNDC secret is not exposed.",

		Attributes: map[string]dschema.Attribute{
			"enabled":              b("Whether the BIND daemon is enabled."),
			"disable_ipv6":         b("Whether BIND runs in IPv4-only mode."),
			"enable_rpz":           b("Whether response policy zones are enabled."),
			"listen_ipv4":          set("IPv4 addresses the service listens on."),
			"listen_ipv6":          set("IPv6 addresses the service listens on."),
			"port":                 i("Port the service listens on."),
			"query_source":         s("IPv4 address used as the source for outbound queries."),
			"query_source_ipv6":    s("IPv6 address used as the source for outbound queries."),
			"transfer_source":      s("IPv4 address used as the source for zone transfers."),
			"transfer_source_ipv6": s("IPv6 address used as the source for zone transfers."),
			"forwarders":           set("Hosts DNS queries are forwarded to."),
			"filter_aaaa_ipv4":     b("Whether AAAA records are filtered for IPv4 clients."),
			"filter_aaaa_ipv6":     b("Whether AAAA records are filtered for IPv6 clients."),
			"filter_aaaa_acl":      set("Client addresses for which AAAA filtering is applied."),
			"log_size":             i("Maximum size in MB of the query and blocked logs."),
			"log_level":            s("General log level."),
			"max_cache_size":       i("Percentage of system memory the cache may use."),
			"recursion":            set("ACL IDs whose clients may resolve via this service."),
			"allow_transfer":       set("ACL IDs whose servers may retrieve zones."),
			"allow_query":          set("ACL IDs whose clients may query this server."),
			"dnssec_validation":    s("DNSSEC validation mode."),
			"hide_hostname":        b("Whether the system hostname is hidden in DNS queries."),
			"hide_version":         b("Whether the BIND version is hidden in DNS queries."),
			"disable_prefetch":     b("Whether prefetching is disabled."),
			"enable_rate_limiting": b("Whether rate limiting for DNS replies is enabled."),
			"rate_limit_count":     i("Replies per second allowed when rate limiting is enabled (`-1` when unset)."),
			"rate_limit_except":    set("Addresses excepted from rate limiting."),
			"rndc_algorithm":       s("Authentication algorithm of the RNDC key."),
			"id":                   s("Fixed identifier, always `" + settingsID + "`."),
		},
	}
}

// applySettingsToStruct overlays the managed fields on the settings read from
// OPNsense. The RNDC secret is only replaced when secret is non-empty.
func applySettingsToStruct(d *settingsCommonModel, s *bind.GeneralSettings, secret string) {
	s.Enabled = tools.BoolToString(d.Enabled.ValueBool())
	s.DisableV6 = tools.BoolToString(d.DisableIpv6.ValueBool())
	s.EnableRpz = tools.BoolToString(d.EnableRpz.ValueBool())
	s.ListenV4 = api.SelectedMapList(tools.SetToStringSlice(d.ListenIpv4))
	s.ListenV6 = api.SelectedMapList(tools.SetToStringSlice(d.ListenIpv6))
	s.Port = tools.Int64ToString(d.Port.ValueInt64())
	s.QuerySource = d.QuerySource.ValueString()
	s.QuerySourceV6 = d.QuerySourceIpv6.ValueString()
	s.TransferSource = d.TransferSource.ValueString()
	s.TransferSourceV6 = d.TransferSourceIpv6.ValueString()
	s.Forwarders = api.SelectedMapList(tools.SetToStringSlice(d.Forwarders))
	s.FilterAaaaV4 = tools.BoolToString(d.FilterAaaaIpv4.ValueBool())
	s.FilterAaaaV6 = tools.BoolToString(d.FilterAaaaIpv6.ValueBool())
	s.FilterAaaaAcl = api.SelectedMapList(tools.SetToStringSlice(d.FilterAaaaAcl))
	s.LogSize = tools.Int64ToString(d.LogSize.ValueInt64())
	s.GeneralLogLevel = api.SelectedMap(d.LogLevel.ValueString())
	s.MaxCacheSize = tools.Int64ToString(d.MaxCacheSize.ValueInt64())
	s.Recursion = api.SelectedMapList(tools.SetToStringSlice(d.Recursion))
	s.AllowTransfer = api.SelectedMapList(tools.SetToStringSlice(d.AllowTransfer))
	s.AllowQuery = api.SelectedMapList(tools.SetToStringSlice(d.AllowQuery))
	s.DnssecValidation = api.SelectedMap(d.DnssecValidation.ValueString())
	s.HideHostname = tools.BoolToString(d.HideHostname.ValueBool())
	s.HideVersion = tools.BoolToString(d.HideVersion.ValueBool())
	s.DisablePrefetch = tools.BoolToString(d.DisablePrefetch.ValueBool())
	s.EnableRateLimiting = tools.BoolToString(d.EnableRateLimiting.ValueBool())
	s.RateLimitCount = tools.Int64ToStringNegative(d.RateLimitCount.ValueInt64())
	s.RateLimitExcept = api.SelectedMapList(tools.SetToStringSlice(d.RateLimitExcept))
	s.RndcAlgo = api.SelectedMap(d.RndcAlgorithm.ValueString())
	if secret != "" {
		s.RndcSecret = secret
	}
}

// convertSettingsStructToSchema never copies the RNDC secret.
func convertSettingsStructToSchema(s *bind.GeneralSettings) settingsCommonModel {
	return settingsCommonModel{
		Enabled:            types.BoolValue(tools.StringToBool(s.Enabled)),
		DisableIpv6:        types.BoolValue(tools.StringToBool(s.DisableV6)),
		EnableRpz:          types.BoolValue(tools.StringToBool(s.EnableRpz)),
		ListenIpv4:         tools.StringSliceToSet(s.ListenV4),
		ListenIpv6:         tools.StringSliceToSet(s.ListenV6),
		Port:               types.Int64Value(tools.StringToInt64(s.Port)),
		QuerySource:        tools.StringOrNull(s.QuerySource),
		QuerySourceIpv6:    tools.StringOrNull(s.QuerySourceV6),
		TransferSource:     tools.StringOrNull(s.TransferSource),
		TransferSourceIpv6: tools.StringOrNull(s.TransferSourceV6),
		Forwarders:         tools.StringSliceToSet(s.Forwarders),
		FilterAaaaIpv4:     types.BoolValue(tools.StringToBool(s.FilterAaaaV4)),
		FilterAaaaIpv6:     types.BoolValue(tools.StringToBool(s.FilterAaaaV6)),
		FilterAaaaAcl:      tools.StringSliceToSet(s.FilterAaaaAcl),
		LogSize:            types.Int64Value(tools.StringToInt64(s.LogSize)),
		LogLevel:           types.StringValue(s.GeneralLogLevel.String()),
		MaxCacheSize:       types.Int64Value(tools.StringToInt64(s.MaxCacheSize)),
		Recursion:          tools.StringSliceToSet(s.Recursion),
		AllowTransfer:      tools.StringSliceToSet(s.AllowTransfer),
		AllowQuery:         tools.StringSliceToSet(s.AllowQuery),
		DnssecValidation:   types.StringValue(s.DnssecValidation.String()),
		HideHostname:       types.BoolValue(tools.StringToBool(s.HideHostname)),
		HideVersion:        types.BoolValue(tools.StringToBool(s.HideVersion)),
		DisablePrefetch:    types.BoolValue(tools.StringToBool(s.DisablePrefetch)),
		EnableRateLimiting: types.BoolValue(tools.StringToBool(s.EnableRateLimiting)),
		RateLimitCount:     types.Int64Value(tools.StringToInt64(s.RateLimitCount)),
		RateLimitExcept:    tools.StringSliceToSet(s.RateLimitExcept),
		RndcAlgorithm:      types.StringValue(s.RndcAlgo.String()),
		Id:                 types.StringValue(settingsID),
	}
}
