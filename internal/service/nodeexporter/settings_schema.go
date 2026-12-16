package nodeexporter

import (
	"github.com/browningluke/opnsense-go/pkg/nodeexporter"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// serviceSettingsID is the fixed ID of the opnsense_node_exporter_settings singleton.
const serviceSettingsID = "node_exporter_settings"

// serviceSettingsResourceModel describes the resource data model.
type serviceSettingsResourceModel struct {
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
	CollectorZfs        types.Bool   `tfsdk:"collector_zfs"`
	CollectorDevstat    types.Bool   `tfsdk:"collector_devstat"`
	CollectorNtp        types.Bool   `tfsdk:"collector_ntp"`

	Id types.String `tfsdk:"id"`
}

func serviceSettingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Configure the Prometheus node exporter (os-node_exporter plugin), which exports machine metrics over HTTP on `/metrics`. " +
			"It has no authentication or TLS: limit access with the listen address and firewall rules. " +
			"A collector that is disabled is turned off with `--no-collector.<name>`; `devstat` and `ntp` are off unless enabled.\n\n" +
			"This is a singleton resource: it cannot be created or destroyed, only imported and updated. Import it with the ID `" + serviceSettingsID + "`. Removing it from the configuration only removes it from state.",
		Version: 1,

		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether to enable the node_exporter plugin. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"listen_address": schema.StringAttribute{
				MarkdownDescription: "The node_exporter listen address; `0.0.0.0` listens on all interfaces. Defaults to `0.0.0.0`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("0.0.0.0"),
			},
			"listen_port": schema.Int64Attribute{
				MarkdownDescription: "The node_exporter listen port. Defaults to `9100`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(9100),
				Validators:          []validator.Int64{int64validator.Between(1, 65535)},
			},
			"collector_cpu": schema.BoolAttribute{
				MarkdownDescription: "Whether to enable the CPU collector (CPU statistics). Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"collector_exec": schema.BoolAttribute{
				MarkdownDescription: "Whether to enable the EXEC collector (execution statistics). Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"collector_filesystem": schema.BoolAttribute{
				MarkdownDescription: "Whether to enable the FILESYSTEM collector (filesystem statistics). Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"collector_loadavg": schema.BoolAttribute{
				MarkdownDescription: "Whether to enable the LOADAVG collector (load average statistics). Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"collector_meminfo": schema.BoolAttribute{
				MarkdownDescription: "Whether to enable the MEMINFO collector (memory statistics). Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"collector_netdev": schema.BoolAttribute{
				MarkdownDescription: "Whether to enable the NETDEV collector (network interface statistics). Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"collector_time": schema.BoolAttribute{
				MarkdownDescription: "Whether to enable the TIME collector (current time statistics). Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"collector_zfs": schema.BoolAttribute{
				MarkdownDescription: "Whether to enable the ZFS collector (ZFS statistics). Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"collector_devstat": schema.BoolAttribute{
				MarkdownDescription: "Whether to enable the DEVSTAT collector (device statistics). Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"collector_ntp": schema.BoolAttribute{
				MarkdownDescription: "Whether to enable the NTP collector (NTP statistics). Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Fixed identifier of the singleton, always `" + serviceSettingsID + "`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func serviceSettingsDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "Read the Prometheus node exporter (os-node_exporter plugin) settings.",

		Attributes: map[string]dschema.Attribute{
			"enabled":              dschema.BoolAttribute{MarkdownDescription: "Whether the node exporter is enabled.", Computed: true},
			"listen_address":       dschema.StringAttribute{MarkdownDescription: "IP address the exporter listens on.", Computed: true},
			"listen_port":          dschema.Int64Attribute{MarkdownDescription: "TCP port the exporter listens on.", Computed: true},
			"collector_cpu":        dschema.BoolAttribute{MarkdownDescription: "Whether the CPU collector (CPU statistics) is enabled.", Computed: true},
			"collector_exec":       dschema.BoolAttribute{MarkdownDescription: "Whether the EXEC collector (execution statistics) is enabled.", Computed: true},
			"collector_filesystem": dschema.BoolAttribute{MarkdownDescription: "Whether the FILESYSTEM collector (filesystem statistics) is enabled.", Computed: true},
			"collector_loadavg":    dschema.BoolAttribute{MarkdownDescription: "Whether the LOADAVG collector (load average statistics) is enabled.", Computed: true},
			"collector_meminfo":    dschema.BoolAttribute{MarkdownDescription: "Whether the MEMINFO collector (memory statistics) is enabled.", Computed: true},
			"collector_netdev":     dschema.BoolAttribute{MarkdownDescription: "Whether the NETDEV collector (network interface statistics) is enabled.", Computed: true},
			"collector_time":       dschema.BoolAttribute{MarkdownDescription: "Whether the TIME collector (current time statistics) is enabled.", Computed: true},
			"collector_zfs":        dschema.BoolAttribute{MarkdownDescription: "Whether the ZFS collector (ZFS statistics) is enabled.", Computed: true},
			"collector_devstat":    dschema.BoolAttribute{MarkdownDescription: "Whether the DEVSTAT collector (device statistics) is enabled.", Computed: true},
			"collector_ntp":        dschema.BoolAttribute{MarkdownDescription: "Whether the NTP collector (NTP statistics) is enabled.", Computed: true},
			"id":                   dschema.StringAttribute{MarkdownDescription: "Fixed identifier, always `" + serviceSettingsID + "`.", Computed: true},
		},
	}
}

// convertServiceSettingsSchemaToStruct leaves Interrupts empty: the model has the
// field, but the plugin's template never uses it. Update keeps the stored value.
func convertServiceSettingsSchemaToStruct(d *serviceSettingsResourceModel) *nodeexporter.General {
	return &nodeexporter.General{
		Enabled:       tools.BoolToString(d.Enabled.ValueBool()),
		ListenAddress: d.ListenAddress.ValueString(),
		ListenPort:    tools.Int64ToStringNegative(d.ListenPort.ValueInt64()),
		Cpu:           tools.BoolToString(d.CollectorCpu.ValueBool()),
		Exec:          tools.BoolToString(d.CollectorExec.ValueBool()),
		Filesystem:    tools.BoolToString(d.CollectorFilesystem.ValueBool()),
		Loadavg:       tools.BoolToString(d.CollectorLoadavg.ValueBool()),
		Meminfo:       tools.BoolToString(d.CollectorMeminfo.ValueBool()),
		Netdev:        tools.BoolToString(d.CollectorNetdev.ValueBool()),
		Time:          tools.BoolToString(d.CollectorTime.ValueBool()),
		Zfs:           tools.BoolToString(d.CollectorZfs.ValueBool()),
		Devstat:       tools.BoolToString(d.CollectorDevstat.ValueBool()),
		Ntp:           tools.BoolToString(d.CollectorNtp.ValueBool()),
	}
}

func convertServiceSettingsStructToSchema(d *nodeexporter.General) *serviceSettingsResourceModel {
	return &serviceSettingsResourceModel{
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
		CollectorZfs:        types.BoolValue(tools.StringToBool(d.Zfs)),
		CollectorDevstat:    types.BoolValue(tools.StringToBool(d.Devstat)),
		CollectorNtp:        types.BoolValue(tools.StringToBool(d.Ntp)),
		Id:                  types.StringValue(serviceSettingsID),
	}
}
