package ids

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/ids"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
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

const settingsID = "ids_settings"

type settingsResourceModel struct {
	Enabled           types.Bool   `tfsdk:"enabled"`
	Mode              types.String `tfsdk:"mode"`
	DivertListeners   types.Int64  `tfsdk:"divert_listeners"`
	Promiscuous       types.Bool   `tfsdk:"promiscuous"`
	Interfaces        types.Set    `tfsdk:"interfaces"`
	HomeNetworks      types.Set    `tfsdk:"home_networks"`
	DefaultPacketSize types.Int64  `tfsdk:"default_packet_size"`
	PatternMatcher    types.String `tfsdk:"pattern_matcher"`
	Syslog            types.Bool   `tfsdk:"syslog"`
	SyslogEve         types.Bool   `tfsdk:"syslog_eve"`
	SyslogVerbosity   types.String `tfsdk:"syslog_verbosity"`
	LogRotate         types.String `tfsdk:"log_rotate"`
	LogSaveCount      types.Int64  `tfsdk:"log_save_count"`
	LogPayload        types.Bool   `tfsdk:"log_payload"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	keepBool := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{MarkdownDescription: desc + " Unset keeps the current value.", Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}}
	}
	keepString := func(desc string, options ...string) schema.StringAttribute {
		return schema.StringAttribute{MarkdownDescription: desc + " Unset keeps the current value.", Optional: true, Computed: true,
			PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			Validators:    []validator.String{stringvalidator.OneOf(options...)}}
	}
	keepInt := func(desc string, v validator.Int64) schema.Int64Attribute {
		return schema.Int64Attribute{MarkdownDescription: desc + " Unset keeps the current value.", Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			Validators:    []validator.Int64{v}}
	}
	keepSet := func(desc string) schema.SetAttribute {
		return schema.SetAttribute{MarkdownDescription: desc + " Unset keeps the current value.", ElementType: types.StringType, Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()}}
	}

	return schema.Schema{
		MarkdownDescription: "Intrusion detection general settings (Services > Intrusion Detection > Administration > Settings). " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + settingsID + "\"`); " +
			"destroying it only removes it from state. The detection profile, eve logging and rule update schedule are not managed; " +
			"as in the web UI, applying creates the daily rule update cron job if there is none yet.",
		Attributes: map[string]schema.Attribute{
			"enabled": keepBool("Enable intrusion detection system."),
			"mode": keepString("Choose PCAP live capture mode for inspection only (IDS), Netmap to filter all traffic on the selected interfaces in IPS mode "+
				"and Divert to integrate IPS in firewall rules. One of `pcap`, `netmap`, `divert`.", "pcap", "netmap", "divert"),
			"divert_listeners": keepInt("Specify the number of listeners to initiate, usually this equals the number of CPUs in your system, up to a maximum of 16. "+
				"Used in `divert` mode.", int64validator.Between(1, 16)),
			"promiscuous": keepBool("Enable promiscuous mode, for certain setups (like IPS with vlans), this is required to actually capture data on the physical interface."),
			"interfaces":  keepSet("Select interface(s) to use, e.g. `[\"wan\"]`. When enabling IPS, make sure the (virtual) driver supports this feature."),
			"home_networks": keepSet("Networks to interpret as local, all other addresses are considered external. " +
				"Do not cover a whole address family (e.g. any, 0.0.0.0/0 or ::/0): nothing is left as external, so Suricata refuses to start " +
				"or rules for external networks cannot match."),
			"default_packet_size": keepInt("With this option, you can set the size of the packets on your network. It is possible that bigger packets have to be "+
				"processed sometimes. The engine can still process these bigger packets, but processing it will lower the performance. "+
				"`-1` leaves it empty (Suricata's default).", int64validator.Any(int64validator.OneOf(-1), int64validator.Between(82, 65535))),
			"pattern_matcher": keepString("Select the multi-pattern matcher algorithm to use. One of `\"\"` (default), `ac` (Aho-Corasick), "+
				"`ac-ks` (Aho-Corasick, Ken Steele variant), `hs` (Vectorscan).", "", "ac", "ac-ks", "hs"),
			"syslog": keepBool("Send alerts to system log in fast log format. This will not change the alert logging used by the product itself."),
			"syslog_eve": keepBool("Send alerts in eve format to syslog, using log level info. This will not change the alert logging used by the product itself. " +
				"Drop logs will only be send to the internal logger, due to restrictions in suricata."),
			"syslog_verbosity": keepString("Increase the verbosity of the Suricata application logging by increasing the log level from the default. "+
				"One of `\"\"` (default), `v` (info), `vv` (perf), `vvv` (config), `vvvv` (debug).", "", "v", "vv", "vvv", "vvvv"),
			"log_rotate":     keepString("Rotate alert logs at provided interval. One of `W0D23` (weekly), `D0` (daily).", "W0D23", "D0"),
			"log_save_count": keepInt("Number of logs to keep (1 to 1000).", int64validator.Between(1, 1000)),
			"log_payload":    keepBool("Send package payload to the log for further analyses."),
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + settingsID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*ids.SettingsGeneral, error) {
	return &ids.SettingsGeneral{
		Enabled:           tools.BoolToString(d.Enabled.ValueBool()),
		Mode:              api.SelectedMap(d.Mode.ValueString()),
		DivertListeners:   tools.Int64ToString(d.DivertListeners.ValueInt64()),
		Promisc:           tools.BoolToString(d.Promiscuous.ValueBool()),
		Interfaces:        api.SelectedMapList(tools.SetToStringSlice(d.Interfaces)),
		HomeNet:           api.SelectedMapList(tools.SetToStringSlice(d.HomeNetworks)),
		DefaultPacketSize: tools.Int64ToStringNegative(d.DefaultPacketSize.ValueInt64()),
		MPMAlgo:           api.SelectedMap(d.PatternMatcher.ValueString()),
		Syslog:            tools.BoolToString(d.Syslog.ValueBool()),
		SyslogEve:         tools.BoolToString(d.SyslogEve.ValueBool()),
		Verbosity:         api.SelectedMap(d.SyslogVerbosity.ValueString()),
		AlertLogrotate:    api.SelectedMap(d.LogRotate.ValueString()),
		AlertSaveLogs:     tools.Int64ToString(d.LogSaveCount.ValueInt64()),
		LogPayload:        tools.BoolToString(d.LogPayload.ValueBool()),
	}, nil
}

func convertSettingsStructToSchema(d *ids.SettingsGeneral) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		Enabled:           types.BoolValue(tools.StringToBool(d.Enabled)),
		Mode:              types.StringValue(string(d.Mode)),
		DivertListeners:   types.Int64Value(tools.StringToInt64(d.DivertListeners)),
		Promiscuous:       types.BoolValue(tools.StringToBool(d.Promisc)),
		Interfaces:        tools.StringSliceToSet(d.Interfaces),
		HomeNetworks:      tools.StringSliceToSet(d.HomeNet),
		DefaultPacketSize: types.Int64Value(tools.StringToInt64(d.DefaultPacketSize)),
		PatternMatcher:    types.StringValue(string(d.MPMAlgo)),
		Syslog:            types.BoolValue(tools.StringToBool(d.Syslog)),
		SyslogEve:         types.BoolValue(tools.StringToBool(d.SyslogEve)),
		SyslogVerbosity:   types.StringValue(string(d.Verbosity)),
		LogRotate:         types.StringValue(string(d.AlertLogrotate)),
		LogSaveCount:      types.Int64Value(tools.StringToInt64(d.AlertSaveLogs)),
		LogPayload:        types.BoolValue(tools.StringToBool(d.LogPayload)),
		Id:                types.StringValue(settingsID),
	}, nil
}
