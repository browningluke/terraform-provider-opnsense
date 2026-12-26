package nodeexporter

import (
	"github.com/browningluke/opnsense-go/pkg/nodeexporter"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "node_exporter_settings"

type settingsResourceModel struct {
	Enabled             types.Bool   `tfsdk:"enabled"`
	ListenAddress       types.String `tfsdk:"listen_address"`
	ListenPort          types.Int64  `tfsdk:"listen_port"`
	CollectorCpu        types.Bool   `tfsdk:"collector_cpu"`
	CollectorExec       types.Bool   `tfsdk:"collector_exec"`
	CollectorFilesystem types.Bool   `tfsdk:"collector_filesystem"`
	CollectorLoadavg    types.Bool   `tfsdk:"collector_loadavg"`
	CollectorMeminfo    types.Bool   `tfsdk:"collector_meminfo"`
	CollectorNetdev     types.Bool   `tfsdk:"collector_netdev"`
	CollectorTime       types.Bool   `tfsdk:"collector_time"`
	CollectorDevstat    types.Bool   `tfsdk:"collector_devstat"`
	CollectorInterrupts types.Bool   `tfsdk:"collector_interrupts"`
	CollectorNtp        types.Bool   `tfsdk:"collector_ntp"`
	CollectorZfs        types.Bool   `tfsdk:"collector_zfs"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	keepBool := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{MarkdownDescription: desc + " Unset keeps the current value.", Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}}
	}
	return schema.Schema{
		MarkdownDescription: "Prometheus node exporter settings (Services > Prometheus Exporter). Requires the `os-node_exporter` plugin. " +
			"The exporter serves machine metrics over HTTP on `/metrics` without authentication or TLS: limit access with `listen_address` and firewall rules. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + settingsID + "\"`); " +
			"destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"enabled": keepBool("This will activate the node_exporter plugin."),
			"listen_address": schema.StringAttribute{MarkdownDescription: "Set node_exporter's listen address. By default, node_exporter will listen on 0.0.0.0 (all interfaces). Unset keeps the current value.",
				Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"listen_port": schema.Int64Attribute{MarkdownDescription: "Set node_exporter's listen port. By default, node_exporter will listen on port 9100. Unset keeps the current value.",
				Optional: true, Computed: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
				Validators: []validator.Int64{int64validator.Between(1, 65535)}},
			"collector_cpu":        keepBool("Enable the CPU collector."),
			"collector_exec":       keepBool("Enable the EXEC collector."),
			"collector_filesystem": keepBool("Enable the FILESYSTEM collector."),
			"collector_loadavg":    keepBool("Enable the LOADAVG collector."),
			"collector_meminfo":    keepBool("Enable the MEMINFO collector."),
			"collector_netdev":     keepBool("Enable the NETDEV collector."),
			"collector_time":       keepBool("Enable the TIME collector."),
			"collector_devstat":    keepBool("Enable the DEVSTAT collector."),
			"collector_interrupts": keepBool("Enable the INTERRUPTS collector. The plugin stores this flag, but its service template does not use it."),
			"collector_ntp":        keepBool("Enable the NTP collector."),
			"collector_zfs":        keepBool("Enable the ZFS collector."),
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + settingsID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*nodeexporter.General, error) {
	return &nodeexporter.General{
		Enabled:       tools.BoolToString(d.Enabled.ValueBool()),
		ListenAddress: d.ListenAddress.ValueString(),
		ListenPort:    tools.Int64ToString(d.ListenPort.ValueInt64()),
		Cpu:           tools.BoolToString(d.CollectorCpu.ValueBool()),
		Exec:          tools.BoolToString(d.CollectorExec.ValueBool()),
		Filesystem:    tools.BoolToString(d.CollectorFilesystem.ValueBool()),
		Loadavg:       tools.BoolToString(d.CollectorLoadavg.ValueBool()),
		Meminfo:       tools.BoolToString(d.CollectorMeminfo.ValueBool()),
		Netdev:        tools.BoolToString(d.CollectorNetdev.ValueBool()),
		Time:          tools.BoolToString(d.CollectorTime.ValueBool()),
		Devstat:       tools.BoolToString(d.CollectorDevstat.ValueBool()),
		Interrupts:    tools.BoolToString(d.CollectorInterrupts.ValueBool()),
		Ntp:           tools.BoolToString(d.CollectorNtp.ValueBool()),
		Zfs:           tools.BoolToString(d.CollectorZfs.ValueBool()),
	}, nil
}

func convertSettingsStructToSchema(d *nodeexporter.General) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		Enabled:             types.BoolValue(tools.StringToBool(d.Enabled)),
		ListenAddress:       types.StringValue(d.ListenAddress),
		ListenPort:          types.Int64Value(tools.StringToInt64(d.ListenPort)),
		CollectorCpu:        types.BoolValue(tools.StringToBool(d.Cpu)),
		CollectorExec:       types.BoolValue(tools.StringToBool(d.Exec)),
		CollectorFilesystem: types.BoolValue(tools.StringToBool(d.Filesystem)),
		CollectorLoadavg:    types.BoolValue(tools.StringToBool(d.Loadavg)),
		CollectorMeminfo:    types.BoolValue(tools.StringToBool(d.Meminfo)),
		CollectorNetdev:     types.BoolValue(tools.StringToBool(d.Netdev)),
		CollectorTime:       types.BoolValue(tools.StringToBool(d.Time)),
		CollectorDevstat:    types.BoolValue(tools.StringToBool(d.Devstat)),
		CollectorInterrupts: types.BoolValue(tools.StringToBool(d.Interrupts)),
		CollectorNtp:        types.BoolValue(tools.StringToBool(d.Ntp)),
		CollectorZfs:        types.BoolValue(tools.StringToBool(d.Zfs)),
		Id:                  types.StringValue(settingsID),
	}, nil
}
