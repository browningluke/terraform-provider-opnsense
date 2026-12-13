package firewall

import (
	"regexp"
	"sort"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/firewall"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/browningluke/terraform-provider-opnsense/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type firewallTarget struct {
	IP   types.String `tfsdk:"ip"`
	Port types.String `tfsdk:"port"`
}

// natDescriptionValidator mirrors OPNsense's DescriptionField: the text stays on one line and
// holds no NUL, vertical tab or form feed. Any other character, such as `_`, `-` or `:`, is valid.
var natDescriptionValidator = stringvalidator.RegexMatches(
	regexp.MustCompile(`^[^\n\r\x00\v\f]*$`),
	"must be a single line without control characters",
)

// natResourceModel describes the resource data model.
type natResourceModel struct {
	Enabled    types.Bool `tfsdk:"enabled"`
	DisableNAT types.Bool `tfsdk:"disable_nat"`

	Sequence  types.Int64  `tfsdk:"sequence"`
	Interface types.String `tfsdk:"interface"`

	IPProtocol types.String `tfsdk:"ip_protocol"`
	Protocol   types.String `tfsdk:"protocol"`

	Source      *firewallLocation `tfsdk:"source"`
	Destination *firewallLocation `tfsdk:"destination"`
	Target      *firewallTarget   `tfsdk:"target"`

	StaticPort types.Bool `tfsdk:"static_port"`

	Log types.Bool `tfsdk:"log"`

	NoSync                   types.Bool   `tfsdk:"no_sync"`
	Categories               types.Set    `tfsdk:"categories"`
	PoolOptions              types.String `tfsdk:"pool_options"`
	PoolOptionsSourceHashKey types.String `tfsdk:"pool_options_source_hash_key"`
	EndpointIndependent      types.Bool   `tfsdk:"endpoint_independent"`
	SetLocalTag              types.String `tfsdk:"set_local_tag"`
	MatchLocalTag            types.String `tfsdk:"match_local_tag"`
	Description              types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func natResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Network Address Translation (abbreviated to NAT) is a way to separate external and internal networks (WANs and LANs), and to share an external IP between clients on the internal network.",

		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable this firewall NAT rule. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"disable_nat": schema.BoolAttribute{
				MarkdownDescription: "Enabling this option will disable NAT for traffic matching this rule and stop processing Outbound NAT rules. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"sequence": schema.Int64Attribute{
				MarkdownDescription: "Specify the order of this NAT rule. Defaults to `1`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(1),
			},
			"interface": schema.StringAttribute{
				MarkdownDescription: "Choose on which interface(s) packets must come in to match this rule.",
				Required:            true,
			},
			"ip_protocol": schema.StringAttribute{
				MarkdownDescription: "Select the Internet Protocol version this rule applies to. Available values: `inet`, `inet6`. Defaults to `inet`.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("inet", "inet6"),
				},
				Default: stringdefault.StaticString("inet"),
			},
			"protocol": schema.StringAttribute{
				MarkdownDescription: "Choose which IP protocol this rule should match.",
				Required:            true,
			},
			"source": schema.SingleNestedAttribute{
				Optional: true,
				Computed: true,
				Default: objectdefault.StaticValue(
					types.ObjectValueMust(
						map[string]attr.Type{
							"net":    types.StringType,
							"port":   types.StringType,
							"invert": types.BoolType,
						},
						map[string]attr.Value{
							"net":    types.StringValue("any"),
							"port":   types.StringValue(""),
							"invert": types.BoolValue(false),
						},
					),
				),
				Attributes: map[string]schema.Attribute{
					"net": schema.StringAttribute{
						MarkdownDescription: "Specify the IP address, CIDR or alias for the source of the packet for this mapping. For `<INT> net`, enter `<int>` (e.g. `lan`). For `<INT> address`, enter `<int>ip` (e.g. `lanip`). Defaults to `any`.",
						Optional:            true,
						Computed:            true,
						Default:             stringdefault.StaticString("any"),
					},
					"port": schema.StringAttribute{
						MarkdownDescription: "Specify the source port for this rule. This is usually random and almost never equal to the destination port range (and should usually be `\"\"`). Defaults to `\"\"`.",
						Optional:            true,
						Computed:            true,
						Default:             stringdefault.StaticString(""),
						Validators: []validator.String{
							stringvalidator.RegexMatches(regexp.MustCompile("^(\\d|-)+$|^([a-z])+$"),
								"must be number (80), range (80-443) or well known name (http)"),
						},
					},
					"invert": schema.BoolAttribute{
						MarkdownDescription: "Use this option to invert the sense of the match. Defaults to `false`.",
						Optional:            true,
						Computed:            true,
						Default:             booldefault.StaticBool(false),
					},
				},
			},
			"destination": schema.SingleNestedAttribute{
				Optional: true,
				Computed: true,
				Default: objectdefault.StaticValue(
					types.ObjectValueMust(
						map[string]attr.Type{
							"net":    types.StringType,
							"port":   types.StringType,
							"invert": types.BoolType,
						},
						map[string]attr.Value{
							"net":    types.StringValue("any"),
							"port":   types.StringValue(""),
							"invert": types.BoolValue(false),
						},
					),
				),
				Attributes: map[string]schema.Attribute{
					"net": schema.StringAttribute{
						MarkdownDescription: "Specify the IP address, CIDR or alias for the destination of the packet for this mapping. For `<INT> net`, enter `<int>` (e.g. `lan`). For `<INT> address`, enter `<int>ip` (e.g. `lanip`). Defaults to `any`.",
						Optional:            true,
						Computed:            true,
						Default:             stringdefault.StaticString("any"),
					},
					"port": schema.StringAttribute{
						MarkdownDescription: "Destination port number or well known name (imap, imaps, http, https, ...), for ranges use a dash. Defaults to `\"\"`.",
						Optional:            true,
						Computed:            true,
						Default:             stringdefault.StaticString(""),
						Validators: []validator.String{
							stringvalidator.RegexMatches(regexp.MustCompile("^(\\d|-)+$|^(\\w){0,32}$"),
								"must be number (80), range (80-443), well known name (http) or alias name"),
						},
					},
					"invert": schema.BoolAttribute{
						MarkdownDescription: "Use this option to invert the sense of the match. Defaults to `false`.",
						Optional:            true,
						Computed:            true,
						Default:             booldefault.StaticBool(false),
					},
				},
			},
			"target": schema.SingleNestedAttribute{
				Required: true,
				Attributes: map[string]schema.Attribute{
					"ip": schema.StringAttribute{
						MarkdownDescription: "Specify the IP address or alias for the packets to be mapped to. For `<INT> address`, enter `<int>ip` (e.g. `lanip`).",
						Required:            true,
					},
					"port": schema.StringAttribute{
						MarkdownDescription: "Destination port number or well known name (imap, imaps, http, https, ...), for ranges use a dash. Defaults to `\"\"`.",
						Optional:            true,
						Computed:            true,
						Default:             stringdefault.StaticString(""),
						Validators: []validator.String{
							stringvalidator.RegexMatches(regexp.MustCompile("^(\\d|-)+$|^([a-z])+$"),
								"must be number (80), range (80-443) or well known name (http)"),
						},
					},
				},
			},
			"static_port": schema.BoolAttribute{
				MarkdownDescription: "When enabled, prevents the firewall from modifying the source port on TCP and UDP packets. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"log": schema.BoolAttribute{
				MarkdownDescription: "Log packets that are handled by this rule. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"no_sync": schema.BoolAttribute{
				MarkdownDescription: "When enabled, this rule is excluded from HA synchronization. When unset, Terraform keeps the value configured in OPNsense; a new rule gets `false`.",
				Optional:            true,
				Computed:            true,

				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"categories": schema.SetAttribute{
				MarkdownDescription: "For grouping purposes, provide the IDs of multiple categories here to organize items. When unset, Terraform keeps the value configured in OPNsense; a new rule gets `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Validators:          []validator.Set{setvalidator.ValueStringsAre(validators.IsUUIDv4())},
				PlanModifiers:       []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
			},
			"pool_options": schema.StringAttribute{
				MarkdownDescription: "How traffic is distributed when multiple translation addresses are used: `round-robin`, `round-robin sticky-address`, `random`, `random sticky-address`, `source-hash` or `bitmask`. `\"\"` uses the default (round-robin). When unset, Terraform keeps the value configured in OPNsense; a new rule gets `\"\"`.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.String{stringvalidator.OneOf("", "round-robin", "round-robin sticky-address",
					"random", "random sticky-address", "source-hash", "bitmask")},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"pool_options_source_hash_key": schema.StringAttribute{
				MarkdownDescription: "Key that keeps source hash mappings stable across ruleset reloads (`pool_options = \"source-hash\"`): `0x` followed by 32 hexadecimal digits. When unset, Terraform keeps the value configured in OPNsense; a new rule gets `\"\"`.",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.String{stringvalidator.RegexMatches(regexp.MustCompile(`^(0x[0-9a-fA-F]{32})?$`), "must be 0x followed by 32 hexadecimal digits")},
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"endpoint_independent": schema.BoolAttribute{
				MarkdownDescription: "When enabled, \"full-cone\" NAT is used: the NAT address and port are mapped to the same ones based on the UDP source. When unset, Terraform keeps the value configured in OPNsense; a new rule gets `false`.",
				Optional:            true,
				Computed:            true,

				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"set_local_tag": schema.StringAttribute{
				MarkdownDescription: "Tag packets matching this rule with this string, to match them in other NAT or filter rules. When unset, Terraform keeps the value configured in OPNsense; a new rule gets `\"\"`.",
				Optional:            true,
				Computed:            true,

				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"match_local_tag": schema.StringAttribute{
				MarkdownDescription: "Only match packets that are already tagged with this string. When unset, Terraform keeps the value configured in OPNsense; a new rule gets `\"\"`.",
				Optional:            true,
				Computed:            true,

				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description here for your reference (not parsed). Must be between 1 and 255 characters, on a single line.",
				Optional:            true,
				Validators: []validator.String{
					natDescriptionValidator,
					stringvalidator.LengthBetween(1, 255),
				},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func natDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "Network Address Translation (abbreviated to NAT) is a way to separate external and internal networks (WANs and LANs), and to share an external IP between clients on the internal network.",

		Attributes: map[string]dschema.Attribute{
			"id": dschema.StringAttribute{
				MarkdownDescription: "UUID of the resource.",
				Required:            true,
			},
			"enabled": dschema.BoolAttribute{
				MarkdownDescription: "Enable this firewall NAT rule.",
				Computed:            true,
			},
			"disable_nat": schema.BoolAttribute{
				MarkdownDescription: "Enabling this option will disable NAT for traffic matching this rule and stop processing Outbound NAT rules.",
				Computed:            true,
			},
			"sequence": dschema.Int64Attribute{
				MarkdownDescription: "Specify the order of this NAT rule.",
				Computed:            true,
			},
			"interface": dschema.StringAttribute{
				MarkdownDescription: "The interface on which packets must come in to match this rule.",
				Computed:            true,
			},
			"ip_protocol": dschema.StringAttribute{
				MarkdownDescription: "Select the Internet Protocol version this rule applies to. Available values: `inet`, `inet6`.",
				Computed:            true,
			},
			"protocol": dschema.StringAttribute{
				MarkdownDescription: "Choose which IP protocol this rule should match.",
				Computed:            true,
			},
			"source": dschema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]dschema.Attribute{
					"net": dschema.StringAttribute{
						MarkdownDescription: "Specify the IP address, CIDR or alias for the source of the packet for this mapping.",
						Computed:            true,
					},
					"port": dschema.StringAttribute{
						MarkdownDescription: "Specify the source port for this rule. This is usually random and almost never equal to the destination port range (and should usually be `\"\"`).",
						Computed:            true,
					},
					"invert": dschema.BoolAttribute{
						MarkdownDescription: "Use this option to invert the sense of the match.",
						Computed:            true,
					},
				},
			},
			"destination": dschema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]dschema.Attribute{
					"net": dschema.StringAttribute{
						MarkdownDescription: "Specify the IP address, CIDR or alias for the destination of the packet for this mapping.",
						Computed:            true,
					},
					"port": dschema.StringAttribute{
						MarkdownDescription: "Specify the port for the destination of the packet for this mapping.",
						Computed:            true,
					},
					"invert": dschema.BoolAttribute{
						MarkdownDescription: "Use this option to invert the sense of the match.",
						Computed:            true,
					},
				},
			},
			"target": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"ip": schema.StringAttribute{
						MarkdownDescription: "Specify the IP address or alias for the packets to be mapped to.",
						Computed:            true,
					},
					"port": schema.StringAttribute{
						MarkdownDescription: "Destination port number or well known name (imap, imaps, http, https, ...), for ranges use a dash.",
						Computed:            true,
					},
				},
			},
			"static_port": dschema.BoolAttribute{
				MarkdownDescription: "When enabled, prevents the firewall from modifying the source port on TCP and UDP packets.",
				Computed:            true,
			},
			"log": dschema.BoolAttribute{
				MarkdownDescription: "Log packets that are handled by this rule.",
				Computed:            true,
			},
			"no_sync":                      dschema.BoolAttribute{MarkdownDescription: "Whether this rule is excluded from HA synchronization.", Computed: true},
			"categories":                   dschema.SetAttribute{MarkdownDescription: "IDs of the categories of this rule.", Computed: true, ElementType: types.StringType},
			"pool_options":                 dschema.StringAttribute{MarkdownDescription: "How traffic is distributed over multiple translation addresses (`\"\"` is round-robin).", Computed: true},
			"pool_options_source_hash_key": dschema.StringAttribute{MarkdownDescription: "Key that keeps source hash mappings stable across ruleset reloads.", Computed: true},
			"endpoint_independent":         dschema.BoolAttribute{MarkdownDescription: "Whether \"full-cone\" NAT is used.", Computed: true},
			"set_local_tag":                dschema.StringAttribute{MarkdownDescription: "Tag applied to packets matching this rule.", Computed: true},
			"match_local_tag":              dschema.StringAttribute{MarkdownDescription: "Tag packets must already carry to match this rule.", Computed: true},
			"description": dschema.StringAttribute{
				MarkdownDescription: "Optional description here for your reference (not parsed).",
				Computed:            true,
			},
		},
	}
}

func convertNATSchemaToStruct(d *natResourceModel) (*firewall.NAT, error) {
	categories := []string{}
	if !d.Categories.IsNull() && !d.Categories.IsUnknown() {
		categories = tools.SetToStringSlice(d.Categories)
		sort.Strings(categories)
	}

	return &firewall.NAT{
		Enabled:           tools.BoolToString(d.Enabled.ValueBool()),
		DisableNAT:        tools.BoolToString(d.DisableNAT.ValueBool()),
		Sequence:          tools.Int64ToString(d.Sequence.ValueInt64()),
		Interface:         api.SelectedMap(d.Interface.ValueString()),
		IPProtocol:        api.SelectedMap(d.IPProtocol.ValueString()),
		Protocol:          api.SelectedMap(d.Protocol.ValueString()),
		SourceNet:         d.Source.Net.ValueString(),
		SourcePort:        d.Source.Port.ValueString(),
		SourceInvert:      tools.BoolToString(d.Source.Invert.ValueBool()),
		DestinationNet:    d.Destination.Net.ValueString(),
		DestinationPort:   d.Destination.Port.ValueString(),
		DestinationInvert: tools.BoolToString(d.Destination.Invert.ValueBool()),
		Target:            d.Target.IP.ValueString(),
		TargetPort:        d.Target.Port.ValueString(),
		StaticPort:        tools.BoolToString(d.StaticPort.ValueBool()),
		Log:               tools.BoolToString(d.Log.ValueBool()),
		Description:       d.Description.ValueString(),

		NoSync:                   tools.BoolToString(d.NoSync.ValueBool()),
		Categories:               api.SelectedMapList(categories),
		PoolOptions:              api.SelectedMap(d.PoolOptions.ValueString()),
		PoolOptionsSourceHashKey: d.PoolOptionsSourceHashKey.ValueString(),
		EndpointIndependent:      tools.BoolToString(d.EndpointIndependent.ValueBool()),
		SetLocalTag:              d.SetLocalTag.ValueString(),
		MatchLocalTag:            d.MatchLocalTag.ValueString(),
	}, nil
}

func convertNATStructToSchema(d *firewall.NAT) (*natResourceModel, error) {
	return &natResourceModel{
		Enabled:    types.BoolValue(tools.StringToBool(d.Enabled)),
		DisableNAT: types.BoolValue(tools.StringToBool(d.DisableNAT)),
		Sequence:   tools.StringToInt64Null(d.Sequence),
		Interface:  types.StringValue(d.Interface.String()),
		IPProtocol: types.StringValue(d.IPProtocol.String()),
		Protocol:   types.StringValue(d.Protocol.String()),
		Source: &firewallLocation{
			Net:    types.StringValue(d.SourceNet),
			Port:   types.StringValue(d.SourcePort),
			Invert: types.BoolValue(tools.StringToBool(d.SourceInvert)),
		},
		Destination: &firewallLocation{
			Net:    types.StringValue(d.DestinationNet),
			Port:   types.StringValue(d.DestinationPort),
			Invert: types.BoolValue(tools.StringToBool(d.DestinationInvert)),
		},
		Target: &firewallTarget{
			IP:   types.StringValue(d.Target),
			Port: types.StringValue(d.TargetPort),
		},
		StaticPort:  types.BoolValue(tools.StringToBool(d.StaticPort)),
		Log:         types.BoolValue(tools.StringToBool(d.Log)),
		Description: tools.StringOrNull(d.Description),

		NoSync:                   types.BoolValue(tools.StringToBool(d.NoSync)),
		Categories:               tools.StringSliceToSet(d.Categories),
		PoolOptions:              types.StringValue(d.PoolOptions.String()),
		PoolOptionsSourceHashKey: types.StringValue(d.PoolOptionsSourceHashKey),
		EndpointIndependent:      types.BoolValue(tools.StringToBool(d.EndpointIndependent)),
		SetLocalTag:              types.StringValue(d.SetLocalTag),
		MatchLocalTag:            types.StringValue(d.MatchLocalTag),
	}, nil
}
