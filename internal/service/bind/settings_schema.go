package bind

import (
	"regexp"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/bind"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "bind_settings"

type settingsResourceModel struct {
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

	RndcSecretWo        types.String `tfsdk:"rndc_secret_wo"`
	RndcSecretWoVersion types.Int64  `tfsdk:"rndc_secret_wo_version"`

	Id types.String `tfsdk:"id"`
}

// Every setting is Optional+Computed with no default: unset keeps the
// firewall's value.
func keepBool(desc string) schema.BoolAttribute {
	return schema.BoolAttribute{MarkdownDescription: desc, Optional: true, Computed: true,
		PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}}
}

func keepInt(desc string, v ...validator.Int64) schema.Int64Attribute {
	return schema.Int64Attribute{MarkdownDescription: desc, Optional: true, Computed: true, Validators: v,
		PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}}
}

func keepString(desc string, v ...validator.String) schema.StringAttribute {
	return schema.StringAttribute{MarkdownDescription: desc, Optional: true, Computed: true, Validators: v,
		PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}
}

func keepSet(desc string) schema.SetAttribute {
	return schema.SetAttribute{MarkdownDescription: desc, ElementType: types.StringType, Optional: true, Computed: true,
		PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()}}
}

func settingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Global BIND settings (Services > BIND > Configuration > General). Requires the `os-bind` plugin. " +
			"Unset attributes keep the value on the firewall. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + settingsID + "\"`); " +
			"destroying it only removes it from state and leaves the settings as they are.",
		Version: 1,
		Attributes: map[string]schema.Attribute{
			"enabled":              keepBool("This will activate the BIND daemon."),
			"disable_ipv6":         keepBool("This will run BIND in IPv4-only mode."),
			"enable_rpz":           keepBool("Whether to enable response policy zones, which the DNSBL blocklists use."),
			"listen_ipv4":          keepSet("Set the IPv4 addresses the service should listen to."),
			"listen_ipv6":          keepSet("Set the IPv6 addresses the service should listen to."),
			"port":                 keepInt("Set the port the service should listen to.", int64validator.Between(1, 65535)),
			"query_source":         keepString("Specify the IPv4 address used as a source for outbound queries. `\"\"` for none."),
			"query_source_ipv6":    keepString("Specify the IPv6 address used as a source for outbound queries. `\"\"` for none."),
			"transfer_source":      keepString("Specify the IPv4 address used as a source for zone transfers. `\"\"` for none."),
			"transfer_source_ipv6": keepString("Specify the IPv6 address used as a source for zone transfers. `\"\"` for none."),
			"forwarders":           keepSet("Set one or more hosts to send your DNS queries if the request is unknown."),
			"filter_aaaa_ipv4":     keepBool("This will filter AAAA records on IPv4 clients. Set `dnssec_validation` to `no` and AAAA records will be omitted even if they are signed."),
			"filter_aaaa_ipv6":     keepBool("This will filter AAAA records on IPv6 clients. Set `dnssec_validation` to `no` and AAAA records will be omitted even if they are signed."),
			"filter_aaaa_acl":      keepSet("Specifies a list of client addresses for which AAAA filtering is to be applied."),
			"log_size":             keepInt("Maximum size in MB of the query and blocked logs (1 to 1000).", int64validator.Between(1, 1000)),
			"log_level": keepString("General log level, in order of increasing verbosity: `critical`, `error`, `warning`, `notice`, `info`, `debug` or `dynamic`. Messages of the chosen and more severe levels are logged.",
				stringvalidator.OneOf("critical", "error", "warning", "notice", "info", "debug", "dynamic")),
			"max_cache_size":       keepInt("How much memory in percent the cache can use from the system (1 to 99).", int64validator.Between(1, 99)),
			"recursion":            keepSet("IDs of the `opnsense_bind_acl` resources whose clients may resolve through this service. Usually your local LAN."),
			"allow_transfer":       keepSet("IDs of the `opnsense_bind_acl` resources whose servers may retrieve zones."),
			"allow_query":          keepSet("IDs of the `opnsense_bind_acl` resources whose clients may query this server."),
			"dnssec_validation":    keepString("DNSSEC validation: `no`, or `auto` to use the static trust anchor configuration of the system.", stringvalidator.OneOf("no", "auto")),
			"hide_hostname":        keepBool("This will hide the system hostname for DNS queries."),
			"hide_version":         keepBool("This will hide the local BIND version in DNS queries."),
			"disable_prefetch":     keepBool("This will disable prefetching of domains before they time out."),
			"enable_rate_limiting": keepBool("This will enable rate-limiting for DNS replies."),
			"rate_limit_count": keepInt("Set how many replies per second are allowed (1 to 1000), or `-1` for none.",
				int64validator.Any(int64validator.OneOf(-1), int64validator.Between(1, 1000))),
			"rate_limit_except": keepSet("IP addresses excepted from rate limiting, like `::1`."),
			"rndc_algorithm": keepString("Set the authentication algorithm for the RNDC key. This requires a restart of the BIND service.",
				stringvalidator.OneOf("hmac-sha512", "hmac-sha384", "hmac-sha256", "hmac-sha224", "hmac-sha1", "hmac-md5")),
			"rndc_secret_wo": schema.StringAttribute{
				MarkdownDescription: "The base64-encoded RNDC key, as a write-only value that Terraform never stores in the plan or state. " +
					"Changing only the key plans nothing: change `rndc_secret_wo_version` to send it. Unset keeps the current key. This requires a restart of the BIND service. Requires Terraform 1.11 or later.",
				Optional:  true,
				Sensitive: true,
				WriteOnly: true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^[A-Za-z0-9+/]+={0,2}$`), "must be base64 encoded"),
					stringvalidator.AlsoRequires(path.MatchRoot("rndc_secret_wo_version")),
				},
			},
			"rndc_secret_wo_version": schema.Int64Attribute{
				MarkdownDescription: "Any number; change it to send `rndc_secret_wo` again.",
				Optional:            true,
				Validators:          []validator.Int64{int64validator.AlsoRequires(path.MatchRoot("rndc_secret_wo"))},
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + settingsID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func settingsDataSourceSchema() dschema.Schema {
	s := tools.DataSourceSchemaFromResource(settingsResourceSchema())
	s.Attributes["rndc_secret_wo"] = dschema.StringAttribute{MarkdownDescription: "Always null; write-only in the resource.", Computed: true, Sensitive: true}
	s.Attributes["rndc_secret_wo_version"] = dschema.Int64Attribute{MarkdownDescription: "Always null; only used by the resource.", Computed: true}
	return s
}

// convertSettingsSchemaToStruct leaves RndcSecret empty unless rndc_secret_wo
// is set; the client omits an empty secret, so OPNsense keeps its key.
func convertSettingsSchemaToStruct(d *settingsResourceModel) (*bind.General, error) {
	return &bind.General{
		Enabled:            tools.BoolToString(d.Enabled.ValueBool()),
		DisableV6:          tools.BoolToString(d.DisableIpv6.ValueBool()),
		EnableRpz:          tools.BoolToString(d.EnableRpz.ValueBool()),
		ListenV4:           api.SelectedMapList(tools.SetToStringSlice(d.ListenIpv4)),
		ListenV6:           api.SelectedMapList(tools.SetToStringSlice(d.ListenIpv6)),
		Port:               tools.Int64ToString(d.Port.ValueInt64()),
		QuerySource:        d.QuerySource.ValueString(),
		QuerySourceV6:      d.QuerySourceIpv6.ValueString(),
		TransferSource:     d.TransferSource.ValueString(),
		TransferSourceV6:   d.TransferSourceIpv6.ValueString(),
		Forwarders:         api.SelectedMapList(tools.SetToStringSlice(d.Forwarders)),
		FilterAaaaV4:       tools.BoolToString(d.FilterAaaaIpv4.ValueBool()),
		FilterAaaaV6:       tools.BoolToString(d.FilterAaaaIpv6.ValueBool()),
		FilterAaaaAcl:      api.SelectedMapList(tools.SetToStringSlice(d.FilterAaaaAcl)),
		LogSize:            tools.Int64ToString(d.LogSize.ValueInt64()),
		GeneralLogLevel:    api.SelectedMap(d.LogLevel.ValueString()),
		MaxCacheSize:       tools.Int64ToString(d.MaxCacheSize.ValueInt64()),
		Recursion:          api.SelectedMapList(tools.SetToStringSlice(d.Recursion)),
		AllowTransfer:      api.SelectedMapList(tools.SetToStringSlice(d.AllowTransfer)),
		AllowQuery:         api.SelectedMapList(tools.SetToStringSlice(d.AllowQuery)),
		DnssecValidation:   api.SelectedMap(d.DnssecValidation.ValueString()),
		HideHostname:       tools.BoolToString(d.HideHostname.ValueBool()),
		HideVersion:        tools.BoolToString(d.HideVersion.ValueBool()),
		DisablePrefetch:    tools.BoolToString(d.DisablePrefetch.ValueBool()),
		EnableRateLimiting: tools.BoolToString(d.EnableRateLimiting.ValueBool()),
		RateLimitCount:     tools.Int64ToStringNegative(d.RateLimitCount.ValueInt64()),
		RateLimitExcept:    api.SelectedMapList(tools.SetToStringSlice(d.RateLimitExcept)),
		RndcAlgo:           api.SelectedMap(d.RndcAlgorithm.ValueString()),
		RndcSecret:         d.RndcSecretWo.ValueString(),
	}, nil
}

// convertSettingsStructToSchema never copies the RNDC secret into the model.
func convertSettingsStructToSchema(s *bind.General) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		Enabled:            types.BoolValue(tools.StringToBool(s.Enabled)),
		DisableIpv6:        types.BoolValue(tools.StringToBool(s.DisableV6)),
		EnableRpz:          types.BoolValue(tools.StringToBool(s.EnableRpz)),
		ListenIpv4:         tools.StringSliceToSet(s.ListenV4),
		ListenIpv6:         tools.StringSliceToSet(s.ListenV6),
		Port:               types.Int64Value(tools.StringToInt64(s.Port)),
		QuerySource:        types.StringValue(s.QuerySource),
		QuerySourceIpv6:    types.StringValue(s.QuerySourceV6),
		TransferSource:     types.StringValue(s.TransferSource),
		TransferSourceIpv6: types.StringValue(s.TransferSourceV6),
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
	}, nil
}

// mergeSettingsWriteOnly keeps rndc_secret_wo_version, which OPNsense doesn't store.
func mergeSettingsWriteOnly(prior, read *settingsResourceModel) {
	if prior != nil {
		read.RndcSecretWoVersion = prior.RndcSecretWoVersion
	}
}
