package kea

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const dhcpv6SettingsID = "kea_dhcpv6_settings"

type dhcpv6SettingsResourceModel struct {
	Enabled                     types.Bool  `tfsdk:"enabled"`
	ManualConfig                types.Bool  `tfsdk:"manual_config"`
	Interfaces                  types.Set   `tfsdk:"interfaces"`
	ServiceSocketsMaxRetries    types.Int64 `tfsdk:"service_sockets_max_retries"`
	ServiceSocketsRetryWaitTime types.Int64 `tfsdk:"service_sockets_retry_wait_time"`
	ValidLifetime               types.Int64 `tfsdk:"valid_lifetime"`
	DeclineProbationPeriod      types.Int64 `tfsdk:"decline_probation_period"`
	MacSources                  types.Set   `tfsdk:"mac_sources"`
	FirewallRules               types.Bool  `tfsdk:"firewall_rules"`

	Id types.String `tfsdk:"id"`
}

func dhcpv6SettingsResourceSchema() schema.Schema {
	attrs := keaGeneralSettingsAttributes("DHCPv6", "kea-dhcp6.conf", dhcpv6SettingsID)
	attrs["mac_sources"] = keaComputedSet("The DHCPv6 protocol does not provide any completely reliable way to retrieve hardware addresses of clients. "+
		"To mitigate that issue, a number of mechanisms are available. This influences PD route installation and MAC based reservations. "+
		"One or more of `duid`, `ipv6-link-local`, `client-link-addr-option`, `remote-id`, `docsis-cmts`, `docsis-modem`.",
		setvalidator.SizeAtLeast(1),
		setvalidator.ValueStringsAre(stringvalidator.OneOf("duid", "ipv6-link-local", "client-link-addr-option", "remote-id", "docsis-cmts", "docsis-modem")))
	return schema.Schema{
		MarkdownDescription: keaSettingsDescription("DHCPv6", dhcpv6SettingsID),
		// Version 1: the pre-release build of this resource (#252) wrote states with schema version 1.
		Version:    1,
		Attributes: attrs,
	}
}

func convertDhcpv6SettingsSchemaToStruct(d *dhcpv6SettingsResourceModel) (*kea.DHCPv6General, error) {
	return &kea.DHCPv6General{
		Enabled:                     tools.BoolToString(d.Enabled.ValueBool()),
		ManualConfig:                tools.BoolToString(d.ManualConfig.ValueBool()),
		Interfaces:                  api.SelectedMapList(tools.SetToStringSlice(d.Interfaces)),
		ServiceSocketsMaxRetries:    tools.Int64ToStringNegative(d.ServiceSocketsMaxRetries.ValueInt64()),
		ServiceSocketsRetryWaitTime: tools.Int64ToStringNegative(d.ServiceSocketsRetryWaitTime.ValueInt64()),
		ValidLifetime:               tools.Int64ToString(d.ValidLifetime.ValueInt64()),
		DeclineProbationPeriod:      tools.Int64ToStringNegative(d.DeclineProbationPeriod.ValueInt64()),
		MacSources:                  api.SelectedMapList(tools.SetToStringSlice(d.MacSources)),
		FWRules:                     tools.BoolToString(d.FirewallRules.ValueBool()),
	}, nil
}

func convertDhcpv6SettingsStructToSchema(g *kea.DHCPv6General) (*dhcpv6SettingsResourceModel, error) {
	return &dhcpv6SettingsResourceModel{
		Enabled:                     types.BoolValue(tools.StringToBool(g.Enabled)),
		ManualConfig:                types.BoolValue(tools.StringToBool(g.ManualConfig)),
		Interfaces:                  tools.StringSliceToSet(g.Interfaces),
		ServiceSocketsMaxRetries:    types.Int64Value(tools.StringToInt64(g.ServiceSocketsMaxRetries)),
		ServiceSocketsRetryWaitTime: types.Int64Value(tools.StringToInt64(g.ServiceSocketsRetryWaitTime)),
		ValidLifetime:               types.Int64Value(tools.StringToInt64(g.ValidLifetime)),
		DeclineProbationPeriod:      types.Int64Value(tools.StringToInt64(g.DeclineProbationPeriod)),
		MacSources:                  tools.StringSliceToSet(g.MacSources),
		FirewallRules:               types.BoolValue(tools.StringToBool(g.FWRules)),
		Id:                          types.StringValue(dhcpv6SettingsID),
	}, nil
}
