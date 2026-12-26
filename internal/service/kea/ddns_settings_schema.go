package kea

import (
	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const ddnsSettingsID = "kea_ddns_settings"

type ddnsSettingsResourceModel struct {
	Enabled      types.Bool   `tfsdk:"enabled"`
	ManualConfig types.Bool   `tfsdk:"manual_config"`
	ServerIp     types.String `tfsdk:"server_ip"`
	ServerPort   types.Int64  `tfsdk:"server_port"`

	Id types.String `tfsdk:"id"`
}

func ddnsSettingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Kea DHCP-DDNS server (Services > Kea DHCP > Kea DDNS), which sends the dynamic DNS updates the DHCPv4 and DHCPv6 subnets request " +
			"(their `ddns_*` attributes) to the authoritative name servers. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + ddnsSettingsID + "\"`); " +
			"destroying it only removes it from state. Attributes left unset keep the current value.",
		// Version 1: the pre-release build of this resource (#254) wrote states with schema version 1.
		Version: 1,

		Attributes: map[string]schema.Attribute{
			"enabled":       keaComputedBool("Enable DDNS server. To send updates to an authoritative nameserver, configure Dynamic DNS inside the DHCPv4 and DHCPv6 subnets."),
			"manual_config": keaComputedBool("Disable configuration file generation and manage the file (`/usr/local/etc/kea/kea-dhcp-ddns.conf`) manually."),
			"server_ip":     keaComputedString("Address on which the DHCP DDNS server interface should be available."),
			"server_port":   keaComputedInt64("Portnumber to use for the DHCP DDNS server interface.", int64validator.Between(1, 65535)),
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + ddnsSettingsID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertDdnsSettingsSchemaToStruct(d *ddnsSettingsResourceModel) (*kea.DdnsGeneral, error) {
	return &kea.DdnsGeneral{
		Enabled:      tools.BoolToString(d.Enabled.ValueBool()),
		ManualConfig: tools.BoolToString(d.ManualConfig.ValueBool()),
		ServerIp:     d.ServerIp.ValueString(),
		ServerPort:   tools.Int64ToString(d.ServerPort.ValueInt64()),
	}, nil
}

func convertDdnsSettingsStructToSchema(g *kea.DdnsGeneral) (*ddnsSettingsResourceModel, error) {
	return &ddnsSettingsResourceModel{
		Enabled:      types.BoolValue(tools.StringToBool(g.Enabled)),
		ManualConfig: types.BoolValue(tools.StringToBool(g.ManualConfig)),
		ServerIp:     types.StringValue(g.ServerIp),
		ServerPort:   types.Int64Value(tools.StringToInt64(g.ServerPort)),
		Id:           types.StringValue(ddnsSettingsID),
	}, nil
}
