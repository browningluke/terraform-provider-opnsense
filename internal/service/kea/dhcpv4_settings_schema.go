package kea

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const dhcpv4SettingsID = "kea_dhcpv4_settings"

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

// keaComputedBool, keaComputedInt64 and keaComputedSet build Optional+Computed
// attributes with no default: unset means unmanaged, so the firewall's value is kept.
func keaComputedBool(desc string) schema.BoolAttribute {
	return schema.BoolAttribute{MarkdownDescription: desc, Optional: true, Computed: true,
		PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}}
}

func keaComputedInt64(desc string, v validator.Int64) schema.Int64Attribute {
	return schema.Int64Attribute{MarkdownDescription: desc, Optional: true, Computed: true,
		PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
		Validators:    []validator.Int64{v}}
}

func keaComputedSet(desc string, v ...validator.Set) schema.SetAttribute {
	return schema.SetAttribute{MarkdownDescription: desc, Optional: true, Computed: true, ElementType: types.StringType,
		PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
		Validators:    v}
}

// keaGeneralSettingsAttributes are the attributes the DHCPv4 and DHCPv6
// general settings share; descriptions are the OPNsense form help texts.
func keaGeneralSettingsAttributes(family, file, id string) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"enabled":       keaComputedBool("Enable " + family + " server."),
		"manual_config": keaComputedBool("Disable configuration file generation and manage the file (`/usr/local/etc/kea/" + file + "`) manually."),
		"interfaces":    keaComputedSet("Select interfaces to listen on (e.g. `lan`, `opt1`)."),
		"service_sockets_max_retries": keaComputedInt64("Sometimes interfaces can be slow to come up or be unavailable temporarily. "+
			"This option defines how many times KEA should retry the socket binding. `-1` leaves it empty.", int64validator.AtLeast(-1)),
		"service_sockets_retry_wait_time": keaComputedInt64("Defines the wait time in milliseconds between socket retry attempts. `-1` leaves it empty.", int64validator.AtLeast(-1)),
		"valid_lifetime":                  keaComputedInt64("The valid life time of the leases given out by the server in seconds.", int64validator.AtLeast(0)),
		"decline_probation_period": keaComputedInt64("Defines how long an address that has been detected as duplicate via DHCPDECLINE "+
			"will be prevented to be given out to other clients. `-1` leaves it empty.", int64validator.AtLeast(-1)),
		"firewall_rules": keaComputedBool("Automatically add a basic set of firewall rules to allow dhcp traffic, " +
			"more fine grained controls can be offered manually when disabling this option."),
		"id": schema.StringAttribute{
			MarkdownDescription: "Always `" + id + "`.",
			Computed:            true,
			PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		},
	}
}

func keaSettingsDescription(family, id string) string {
	return "General settings of the Kea " + family + " server (Services > Kea DHCP > Kea " + family + " > Settings). " +
		"The lease expiration and high availability sections are sent back unchanged. " +
		"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + id + "\"`); " +
		"destroying it only removes it from state. Attributes left unset keep the current value."
}

func dhcpv4SettingsResourceSchema() schema.Schema {
	attrs := keaGeneralSettingsAttributes("DHCPv4", "kea-dhcp4.conf", dhcpv4SettingsID)
	attrs["dhcp_socket_type"] = schema.StringAttribute{
		MarkdownDescription: "Socket type used for DHCP communication: `raw` or `udp`.",
		Optional:            true,
		Computed:            true,
		PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		Validators:          []validator.String{stringvalidator.OneOf("raw", "udp")},
	}
	attrs["compatibility"] = keaComputedSet("Enable optional Kea DHCPv4 compatibility flags for non-standard client environments: "+
		"`exclude-first-last-24`, `ignore-dhcp-server-identifier`, `ignore-rai-link-selection`, `lenient-option-parsing`.",
		setvalidator.ValueStringsAre(stringvalidator.OneOf("exclude-first-last-24", "ignore-dhcp-server-identifier", "ignore-rai-link-selection", "lenient-option-parsing")))
	return schema.Schema{
		MarkdownDescription: keaSettingsDescription("DHCPv4", dhcpv4SettingsID),
		// Version 1: the pre-release build of this resource (#252) wrote states with schema version 1.
		Version:    1,
		Attributes: attrs,
	}
}

func convertDhcpv4SettingsSchemaToStruct(d *dhcpv4SettingsResourceModel) (*kea.DHCPv4General, error) {
	return &kea.DHCPv4General{
		Enabled:                     tools.BoolToString(d.Enabled.ValueBool()),
		ManualConfig:                tools.BoolToString(d.ManualConfig.ValueBool()),
		Interfaces:                  api.SelectedMapList(tools.SetToStringSlice(d.Interfaces)),
		ServiceSocketsMaxRetries:    tools.Int64ToStringNegative(d.ServiceSocketsMaxRetries.ValueInt64()),
		ServiceSocketsRetryWaitTime: tools.Int64ToStringNegative(d.ServiceSocketsRetryWaitTime.ValueInt64()),
		ValidLifetime:               tools.Int64ToString(d.ValidLifetime.ValueInt64()),
		DeclineProbationPeriod:      tools.Int64ToStringNegative(d.DeclineProbationPeriod.ValueInt64()),
		FWRules:                     tools.BoolToString(d.FirewallRules.ValueBool()),
		DHCPSocketType:              api.SelectedMap(d.DhcpSocketType.ValueString()),
		Compatibility:               api.SelectedMapList(tools.SetToStringSlice(d.Compatibility)),
	}, nil
}

func convertDhcpv4SettingsStructToSchema(g *kea.DHCPv4General) (*dhcpv4SettingsResourceModel, error) {
	return &dhcpv4SettingsResourceModel{
		Enabled:                     types.BoolValue(tools.StringToBool(g.Enabled)),
		ManualConfig:                types.BoolValue(tools.StringToBool(g.ManualConfig)),
		Interfaces:                  tools.StringSliceToSet(g.Interfaces),
		ServiceSocketsMaxRetries:    types.Int64Value(tools.StringToInt64(g.ServiceSocketsMaxRetries)),
		ServiceSocketsRetryWaitTime: types.Int64Value(tools.StringToInt64(g.ServiceSocketsRetryWaitTime)),
		ValidLifetime:               types.Int64Value(tools.StringToInt64(g.ValidLifetime)),
		DeclineProbationPeriod:      types.Int64Value(tools.StringToInt64(g.DeclineProbationPeriod)),
		FirewallRules:               types.BoolValue(tools.StringToBool(g.FWRules)),
		DhcpSocketType:              types.StringValue(g.DHCPSocketType.String()),
		Compatibility:               tools.StringSliceToSet(g.Compatibility),
		Id:                          types.StringValue(dhcpv4SettingsID),
	}, nil
}
