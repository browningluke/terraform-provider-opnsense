package kea

import (
	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ddnsSettingsID is the fixed ID of the opnsense_kea_ddns_settings singleton.
const ddnsSettingsID = "kea_ddns_settings"

// ddnsSettingsResourceModel describes the resource data model.
type ddnsSettingsResourceModel struct {
	Enabled      types.Bool   `tfsdk:"enabled"`
	ManualConfig types.Bool   `tfsdk:"manual_config"`
	ServerIp     types.String `tfsdk:"server_ip"`
	ServerPort   types.Int64  `tfsdk:"server_port"`

	Id types.String `tfsdk:"id"`
}

func ddnsSettingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Configure the Kea DHCP-DDNS (D2) service, which sends the dynamic DNS updates requested by Kea DHCP subnets to the DNS servers configured on those subnets.\n\n" +
			"This is a singleton resource: it cannot be created or destroyed, only imported and updated. Import it with the ID `" + ddnsSettingsID + "`. Removing it from the configuration only removes it from state.",
		Version: 1,

		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether to enable the Kea DHCP-DDNS service. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"manual_config": schema.BoolAttribute{
				MarkdownDescription: "When enabled, the DHCP-DDNS configuration file is not generated and must be maintained manually. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"server_ip": schema.StringAttribute{
				MarkdownDescription: "IPv4 address the DHCP-DDNS service listens on for requests from Kea DHCP. Defaults to `\"127.0.0.1\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("127.0.0.1"),
			},
			"server_port": schema.Int64Attribute{
				MarkdownDescription: "Port the DHCP-DDNS service listens on for requests from Kea DHCP. Defaults to `53001`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(53001),
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Fixed identifier of the singleton, always `" + ddnsSettingsID + "`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func ddnsSettingsDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "Read the Kea DHCP-DDNS (D2) service settings.",

		Attributes: map[string]dschema.Attribute{
			"enabled": dschema.BoolAttribute{
				MarkdownDescription: "Whether the Kea DHCP-DDNS service is enabled.",
				Computed:            true,
			},
			"manual_config": dschema.BoolAttribute{
				MarkdownDescription: "Whether the DHCP-DDNS configuration file is maintained manually.",
				Computed:            true,
			},
			"server_ip": dschema.StringAttribute{
				MarkdownDescription: "IPv4 address the DHCP-DDNS service listens on.",
				Computed:            true,
			},
			"server_port": dschema.Int64Attribute{
				MarkdownDescription: "Port the DHCP-DDNS service listens on.",
				Computed:            true,
			},
			"id": dschema.StringAttribute{
				MarkdownDescription: "Fixed identifier, always `" + ddnsSettingsID + "`.",
				Computed:            true,
			},
		},
	}
}

func convertDdnsSettingsSchemaToStruct(d *ddnsSettingsResourceModel) *kea.DdnsSettings {
	return &kea.DdnsSettings{
		General: kea.DdnsGeneral{
			Enabled:      tools.BoolToString(d.Enabled.ValueBool()),
			ManualConfig: tools.BoolToString(d.ManualConfig.ValueBool()),
			ServerIp:     d.ServerIp.ValueString(),
			ServerPort:   tools.Int64ToStringNegative(d.ServerPort.ValueInt64()),
		},
	}
}

func convertDdnsSettingsStructToSchema(d *kea.DdnsSettings) *ddnsSettingsResourceModel {
	return &ddnsSettingsResourceModel{
		Enabled:      types.BoolValue(tools.StringToBool(d.General.Enabled)),
		ManualConfig: types.BoolValue(tools.StringToBool(d.General.ManualConfig)),
		ServerIp:     types.StringValue(d.General.ServerIp),
		ServerPort:   types.Int64Value(tools.StringToInt64(d.General.ServerPort)),
		Id:           types.StringValue(ddnsSettingsID),
	}
}
