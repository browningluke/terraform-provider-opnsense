package kea

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// dhcpv4SettingsID is the fixed ID of the opnsense_kea_dhcpv4_settings singleton.
const dhcpv4SettingsID = "kea_dhcpv4_settings"

// dhcpv4SettingsResourceModel describes the resource data model.
type dhcpv4SettingsResourceModel struct {
	Enabled                     types.Bool   `tfsdk:"enabled"`
	ManualConfig                types.Bool   `tfsdk:"manual_config"`
	Interfaces                  types.Set    `tfsdk:"interfaces"`
	ServiceSocketsMaxRetries    types.Int64  `tfsdk:"service_sockets_max_retries"`
	ServiceSocketsRetryWaitTime types.Int64  `tfsdk:"service_sockets_retry_wait_time"`
	ValidLifetime               types.Int64  `tfsdk:"valid_lifetime"`
	DeclineProbationPeriod      types.Int64  `tfsdk:"decline_probation_period"`
	FirewallRules               types.Bool   `tfsdk:"firewall_rules"`
	DhcpSocketType              types.String `tfsdk:"dhcp_socket_type"`
	Compatibility               types.Set    `tfsdk:"compatibility"`

	Id types.String `tfsdk:"id"`
}

// Attributes shared by the DHCPv4 and DHCPv6 general settings singletons.
func keaGeneralSettingsAttributes(family string) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"enabled": schema.BoolAttribute{
			MarkdownDescription: "Whether to enable the " + family + " server. Defaults to `false`.",
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(false),
		},
		"manual_config": schema.BoolAttribute{
			MarkdownDescription: "When enabled, the configuration file is not generated and must be maintained manually. Defaults to `false`.",
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(false),
		},
		"interfaces": schema.SetAttribute{
			MarkdownDescription: "Set of interface identifiers (e.g. `lan`, `opt1`) to listen on. Defaults to `[]`.",
			Optional:            true,
			Computed:            true,
			ElementType:         types.StringType,
			Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
		},
		"service_sockets_max_retries": schema.Int64Attribute{
			MarkdownDescription: "How many times Kea retries binding the sockets when an interface is slow to come up or temporarily unavailable. Set to `-1` to leave unset. Defaults to `-1`.",
			Optional:            true,
			Computed:            true,
			Default:             int64default.StaticInt64(-1),
			Validators:          []validator.Int64{int64validator.AtLeast(-1)},
		},
		"service_sockets_retry_wait_time": schema.Int64Attribute{
			MarkdownDescription: "Wait time in milliseconds between socket retry attempts. Set to `-1` to leave unset. Defaults to `-1`.",
			Optional:            true,
			Computed:            true,
			Default:             int64default.StaticInt64(-1),
			Validators:          []validator.Int64{int64validator.AtLeast(-1)},
		},
		"valid_lifetime": schema.Int64Attribute{
			MarkdownDescription: "Valid lifetime of the leases given out by the server, in seconds. Defaults to `4000`.",
			Optional:            true,
			Computed:            true,
			Default:             int64default.StaticInt64(4000),
			Validators:          []validator.Int64{int64validator.AtLeast(0)},
		},
		"decline_probation_period": schema.Int64Attribute{
			MarkdownDescription: "How long, in seconds, an address that was detected as duplicate via DHCPDECLINE is withheld from other clients. Set to `-1` to leave unset. Defaults to `-1`.",
			Optional:            true,
			Computed:            true,
			Default:             int64default.StaticInt64(-1),
			Validators:          []validator.Int64{int64validator.AtLeast(-1)},
		},
		"firewall_rules": schema.BoolAttribute{
			MarkdownDescription: "When enabled, a basic set of firewall rules to allow DHCP traffic is added automatically. Defaults to `true`.",
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(true),
		},
		"id": schema.StringAttribute{
			Computed: true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
	}
}

func keaGeneralSettingsDataSourceAttributes(family string) map[string]dschema.Attribute {
	return map[string]dschema.Attribute{
		"enabled":                         dschema.BoolAttribute{MarkdownDescription: "Whether the " + family + " server is enabled.", Computed: true},
		"manual_config":                   dschema.BoolAttribute{MarkdownDescription: "Whether the configuration file is maintained manually.", Computed: true},
		"interfaces":                      dschema.SetAttribute{MarkdownDescription: "Set of interface identifiers to listen on.", Computed: true, ElementType: types.StringType},
		"service_sockets_max_retries":     dschema.Int64Attribute{MarkdownDescription: "How many times Kea retries binding the sockets (`-1` when unset).", Computed: true},
		"service_sockets_retry_wait_time": dschema.Int64Attribute{MarkdownDescription: "Wait time in milliseconds between socket retry attempts (`-1` when unset).", Computed: true},
		"valid_lifetime":                  dschema.Int64Attribute{MarkdownDescription: "Valid lifetime of the leases in seconds.", Computed: true},
		"decline_probation_period":        dschema.Int64Attribute{MarkdownDescription: "How long, in seconds, a declined address is withheld (`-1` when unset).", Computed: true},
		"firewall_rules":                  dschema.BoolAttribute{MarkdownDescription: "Whether basic firewall rules for DHCP traffic are added automatically.", Computed: true},
		"id":                              dschema.StringAttribute{Computed: true},
	}
}

func keaSettingsSingletonDescription(what, id string) string {
	return "Configure the general settings of the Kea " + what + " server (Services > Kea DHCP > Kea " + what + " > Settings). " +
		"The lease expiration and high availability sections of the same page are preserved but not managed.\n\n" +
		"This is a singleton resource: it cannot be created or destroyed, only imported and updated. Import it with the ID `" + id + "`. Removing it from the configuration only removes it from state."
}

func dhcpv4SettingsResourceSchema() schema.Schema {
	attrs := keaGeneralSettingsAttributes("DHCPv4")
	attrs["id"] = withIdDescription(attrs["id"], dhcpv4SettingsID)
	attrs["dhcp_socket_type"] = schema.StringAttribute{
		MarkdownDescription: "Socket type used for DHCP communication: `raw` or `udp`. Defaults to `\"raw\"`.",
		Optional:            true,
		Computed:            true,
		Default:             stringdefault.StaticString("raw"),
		Validators:          []validator.String{stringvalidator.OneOf("raw", "udp")},
	}
	attrs["compatibility"] = schema.SetAttribute{
		MarkdownDescription: "Optional Kea DHCPv4 compatibility flags for non-standard client environments: `exclude-first-last-24`, `ignore-dhcp-server-identifier`, `ignore-rai-link-selection` and `lenient-option-parsing`. Defaults to `[]`.",
		Optional:            true,
		Computed:            true,
		ElementType:         types.StringType,
		Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
		Validators: []validator.Set{setvalidator.ValueStringsAre(stringvalidator.OneOf(
			"exclude-first-last-24", "ignore-dhcp-server-identifier", "ignore-rai-link-selection", "lenient-option-parsing"))},
	}
	return schema.Schema{
		MarkdownDescription: keaSettingsSingletonDescription("DHCPv4", dhcpv4SettingsID),
		Version:             1,
		Attributes:          attrs,
	}
}

func dhcpv4SettingsDataSourceSchema() dschema.Schema {
	attrs := keaGeneralSettingsDataSourceAttributes("DHCPv4")
	attrs["id"] = dschema.StringAttribute{MarkdownDescription: "Fixed identifier, always `" + dhcpv4SettingsID + "`.", Computed: true}
	attrs["dhcp_socket_type"] = dschema.StringAttribute{MarkdownDescription: "Socket type used for DHCP communication.", Computed: true}
	attrs["compatibility"] = dschema.SetAttribute{MarkdownDescription: "Enabled Kea DHCPv4 compatibility flags.", Computed: true, ElementType: types.StringType}
	return dschema.Schema{
		MarkdownDescription: "Read the general settings of the Kea DHCPv4 server.",
		Attributes:          attrs,
	}
}

func withIdDescription(attr schema.Attribute, id string) schema.Attribute {
	a := attr.(schema.StringAttribute)
	a.MarkdownDescription = "Fixed identifier of the singleton, always `" + id + "`."
	return a
}

// applyDhcpv4SettingsToStruct overlays the managed general fields on the
// settings read from OPNsense, so unmanaged sections are sent back unchanged.
func applyDhcpv4SettingsToStruct(d *dhcpv4SettingsResourceModel, s *kea.DHCPv4Settings) {
	g := &s.General
	g.Enabled = tools.BoolToString(d.Enabled.ValueBool())
	g.ManualConfig = tools.BoolToString(d.ManualConfig.ValueBool())
	g.Interfaces = api.SelectedMapList(tools.SetToStringSlice(d.Interfaces))
	g.ServiceSocketsMaxRetries = tools.Int64ToStringNegative(d.ServiceSocketsMaxRetries.ValueInt64())
	g.ServiceSocketsRetryWaitTime = tools.Int64ToStringNegative(d.ServiceSocketsRetryWaitTime.ValueInt64())
	g.ValidLifetime = tools.Int64ToString(d.ValidLifetime.ValueInt64())
	g.DeclineProbationPeriod = tools.Int64ToStringNegative(d.DeclineProbationPeriod.ValueInt64())
	g.FWRules = tools.BoolToString(d.FirewallRules.ValueBool())
	g.DHCPSocketType = api.SelectedMap(d.DhcpSocketType.ValueString())
	g.Compatibility = api.SelectedMapList(tools.SetToStringSlice(d.Compatibility))
}

func convertDhcpv4SettingsStructToSchema(s *kea.DHCPv4Settings) *dhcpv4SettingsResourceModel {
	g := s.General
	socketType := g.DHCPSocketType.String()
	if socketType == "" {
		socketType = "raw"
	}
	return &dhcpv4SettingsResourceModel{
		Enabled:                     types.BoolValue(tools.StringToBool(g.Enabled)),
		ManualConfig:                types.BoolValue(tools.StringToBool(g.ManualConfig)),
		Interfaces:                  tools.StringSliceToSet(g.Interfaces),
		ServiceSocketsMaxRetries:    types.Int64Value(tools.StringToInt64(g.ServiceSocketsMaxRetries)),
		ServiceSocketsRetryWaitTime: types.Int64Value(tools.StringToInt64(g.ServiceSocketsRetryWaitTime)),
		ValidLifetime:               types.Int64Value(tools.StringToInt64(g.ValidLifetime)),
		DeclineProbationPeriod:      types.Int64Value(tools.StringToInt64(g.DeclineProbationPeriod)),
		FirewallRules:               types.BoolValue(tools.StringToBool(g.FWRules)),
		DhcpSocketType:              types.StringValue(socketType),
		Compatibility:               tools.StringSliceToSet(g.Compatibility),
		Id:                          types.StringValue(dhcpv4SettingsID),
	}
}
