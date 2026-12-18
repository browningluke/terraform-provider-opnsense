package kea

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// dhcpv6SettingsID is the fixed ID of the opnsense_kea_dhcpv6_settings singleton.
const dhcpv6SettingsID = "kea_dhcpv6_settings"

// dhcpv6SettingsResourceModel describes the resource data model.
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

var dhcpv6MacSourceValues = []string{"duid", "ipv6-link-local", "client-link-addr-option", "remote-id", "docsis-cmts", "docsis-modem"}

func dhcpv6SettingsResourceSchema() schema.Schema {
	attrs := keaGeneralSettingsAttributes("DHCPv6")
	attrs["id"] = withIdDescription(attrs["id"], dhcpv6SettingsID)
	attrs["mac_sources"] = schema.SetAttribute{
		MarkdownDescription: "Mechanisms used to determine the hardware address of clients: `duid`, `ipv6-link-local`, `client-link-addr-option`, `remote-id`, `docsis-cmts` and `docsis-modem`. This influences prefix delegation route installation and MAC based reservations. Defaults to `[\"ipv6-link-local\"]`.",
		Optional:            true,
		Computed:            true,
		ElementType:         types.StringType,
		Default:             setdefault.StaticValue(tools.StringSliceToSet([]string{"ipv6-link-local"})),
		Validators: []validator.Set{
			setvalidator.SizeAtLeast(1),
			setvalidator.ValueStringsAre(stringvalidator.OneOf(dhcpv6MacSourceValues...)),
		},
	}
	return schema.Schema{
		MarkdownDescription: keaSettingsSingletonDescription("DHCPv6", dhcpv6SettingsID),
		Version:             1,
		Attributes:          attrs,
	}
}

func dhcpv6SettingsDataSourceSchema() dschema.Schema {
	attrs := keaGeneralSettingsDataSourceAttributes("DHCPv6")
	attrs["id"] = dschema.StringAttribute{MarkdownDescription: "Fixed identifier, always `" + dhcpv6SettingsID + "`.", Computed: true}
	attrs["mac_sources"] = dschema.SetAttribute{MarkdownDescription: "Mechanisms used to determine the hardware address of clients.", Computed: true, ElementType: types.StringType}
	return dschema.Schema{
		MarkdownDescription: "Read the general settings of the Kea DHCPv6 server.",
		Attributes:          attrs,
	}
}

// applyDhcpv6SettingsToStruct overlays the managed general fields on the
// settings read from OPNsense, so unmanaged sections are sent back unchanged.
func applyDhcpv6SettingsToStruct(d *dhcpv6SettingsResourceModel, s *kea.DHCPv6Settings) {
	g := &s.General
	g.Enabled = tools.BoolToString(d.Enabled.ValueBool())
	g.ManualConfig = tools.BoolToString(d.ManualConfig.ValueBool())
	g.Interfaces = api.SelectedMapList(tools.SetToStringSlice(d.Interfaces))
	g.ServiceSocketsMaxRetries = tools.Int64ToStringNegative(d.ServiceSocketsMaxRetries.ValueInt64())
	g.ServiceSocketsRetryWaitTime = tools.Int64ToStringNegative(d.ServiceSocketsRetryWaitTime.ValueInt64())
	g.ValidLifetime = tools.Int64ToString(d.ValidLifetime.ValueInt64())
	g.DeclineProbationPeriod = tools.Int64ToStringNegative(d.DeclineProbationPeriod.ValueInt64())
	g.MacSources = api.SelectedMapList(tools.SetToStringSlice(d.MacSources))
	g.FWRules = tools.BoolToString(d.FirewallRules.ValueBool())
}

func convertDhcpv6SettingsStructToSchema(s *kea.DHCPv6Settings) *dhcpv6SettingsResourceModel {
	g := s.General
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
	}
}
