package redis

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/redis"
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

const settingsID = "redis_settings"

type settingsResourceModel struct {
	Enabled           types.Bool   `tfsdk:"enabled"`
	ListenInterfaces  types.Set    `tfsdk:"listen_interfaces"`
	ProtectedMode     types.Bool   `tfsdk:"protected_mode"`
	Port              types.Int64  `tfsdk:"port"`
	LogLevel          types.String `tfsdk:"log_level"`
	SyslogEnabled     types.Bool   `tfsdk:"syslog_enabled"`
	SyslogFacility    types.String `tfsdk:"syslog_facility"`
	Databases         types.Int64  `tfsdk:"databases"`
	Password          types.String `tfsdk:"password"`
	DisableCommands   types.Set    `tfsdk:"disable_commands"`
	MaxClients        types.Int64  `tfsdk:"max_clients"`
	MaxMemory         types.Int64  `tfsdk:"max_memory"`
	MaxMemoryPolicy   types.String `tfsdk:"max_memory_policy"`
	MaxMemorySamples  types.Int64  `tfsdk:"max_memory_samples"`
	SlowlogSlowerThan types.Int64  `tfsdk:"slowlog_slower_than"`
	SlowlogMaxLen     types.Int64  `tfsdk:"slowlog_max_len"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	const keep = " Unset keeps the current value."
	keepBool := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{MarkdownDescription: desc + keep, Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}}
	}
	keepString := func(desc string, v ...validator.String) schema.StringAttribute {
		return schema.StringAttribute{MarkdownDescription: desc + keep, Optional: true, Computed: true,
			PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, Validators: v}
	}
	keepInt := func(desc string, min int64) schema.Int64Attribute {
		return schema.Int64Attribute{MarkdownDescription: desc + keep, Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}, Validators: []validator.Int64{int64validator.AtLeast(min)}}
	}
	keepSet := func(desc string) schema.SetAttribute {
		return schema.SetAttribute{MarkdownDescription: desc + keep, ElementType: types.StringType, Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()}}
	}
	password := keepString("Server password. Choose a secure value. It is recommended that you generate this password. Empty means no password. OPNsense stores it in plain text and returns it from the API.")
	password.Sensitive = true

	return schema.Schema{
		MarkdownDescription: "Redis settings (Services > Redis). Requires the `os-redis` plugin. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + settingsID + "\"`); " +
			"destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"enabled":             keepBool("Enable or disable the Redis service."),
			"listen_interfaces":   keepSet("Let the Redis server listen on non-localhost interfaces. Interface identifiers such as `lan` or `opt1`."),
			"protected_mode":      keepBool("Enable protected mode: reject connections from other IP addresses than ::1 and 127.0.0.1."),
			"port":                keepInt("TCP listen port. `-1` leaves it empty.", -1),
			"log_level":           keepString("Select how detailed the logs should be; `debug` is the most verbose setting. One of `debug`, `verbose`, `notice`, `warning`.", stringvalidator.OneOf("debug", "verbose", "notice", "warning")),
			"syslog_enabled":      keepBool("Enable Syslog logging."),
			"syslog_facility":     keepString("Syslog facility: `USER` or `LOCAL0` to `LOCAL7`.", stringvalidator.OneOf("USER", "LOCAL0", "LOCAL1", "LOCAL2", "LOCAL3", "LOCAL4", "LOCAL5", "LOCAL6", "LOCAL7")),
			"databases":           keepInt("The number of databases you would like to have.", 0),
			"password":            password,
			"disable_commands":    keepSet("The commands here will be disabled and cannot be used anymore."),
			"max_clients":         keepInt("Maximum number of connected clients. `-1` leaves it empty.", -1),
			"max_memory":          keepInt("Maximum memory, in bytes. `-1` leaves it empty (no limit).", -1),
			"max_memory_policy":   keepString("What Redis evicts when `max_memory` is reached. One of `noeviction`, `volatile-ttl`, `allkeys-random`, `volatile-random`, `allkeys-lru`, `volatile-lru`.", stringvalidator.OneOf("noeviction", "volatile-ttl", "allkeys-random", "volatile-random", "allkeys-lru", "volatile-lru")),
			"max_memory_samples":  keepInt("Number of keys sampled by the eviction policy. `-1` leaves it empty.", -1),
			"slowlog_slower_than": keepInt("Log transactions slower than this many microseconds. `0` logs everything. `-1` leaves it empty.", -1),
			"slowlog_max_len":     keepInt("Maximum length of the slow log. `-1` leaves it empty.", -1),
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + settingsID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*redis.Settings, error) {
	return &redis.Settings{
		General: redis.SettingsGeneral{
			Enabled:        tools.BoolToString(d.Enabled.ValueBool()),
			Listen:         api.SelectedMapList(tools.SetToStringSlice(d.ListenInterfaces)),
			ProtectedMode:  tools.BoolToString(d.ProtectedMode.ValueBool()),
			Port:           tools.Int64ToStringNegative(d.Port.ValueInt64()),
			LogLevel:       api.SelectedMap(d.LogLevel.ValueString()),
			SyslogEnabled:  tools.BoolToString(d.SyslogEnabled.ValueBool()),
			SyslogFacility: api.SelectedMap(d.SyslogFacility.ValueString()),
			Databases:      tools.Int64ToString(d.Databases.ValueInt64()),
		},
		Security: redis.SettingsSecurity{
			Password:        d.Password.ValueString(),
			DisableCommands: api.SelectedMapList(tools.SetToStringSlice(d.DisableCommands)),
		},
		Limits: redis.SettingsLimits{
			MaxClients:       tools.Int64ToStringNegative(d.MaxClients.ValueInt64()),
			MaxMemory:        tools.Int64ToStringNegative(d.MaxMemory.ValueInt64()),
			MaxMemoryPolicy:  api.SelectedMap(d.MaxMemoryPolicy.ValueString()),
			MaxMemorySamples: tools.Int64ToStringNegative(d.MaxMemorySamples.ValueInt64()),
		},
		Slowlog: redis.SettingsSlowlog{
			SlowerThan: tools.Int64ToStringNegative(d.SlowlogSlowerThan.ValueInt64()),
			MaxLen:     tools.Int64ToStringNegative(d.SlowlogMaxLen.ValueInt64()),
		},
	}, nil
}

func convertSettingsStructToSchema(d *redis.Settings) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		Enabled:           types.BoolValue(tools.StringToBool(d.General.Enabled)),
		ListenInterfaces:  tools.StringSliceToSet(d.General.Listen),
		ProtectedMode:     types.BoolValue(tools.StringToBool(d.General.ProtectedMode)),
		Port:              types.Int64Value(tools.StringToInt64(d.General.Port)),
		LogLevel:          types.StringValue(string(d.General.LogLevel)),
		SyslogEnabled:     types.BoolValue(tools.StringToBool(d.General.SyslogEnabled)),
		SyslogFacility:    types.StringValue(string(d.General.SyslogFacility)),
		Databases:         types.Int64Value(tools.StringToInt64(d.General.Databases)),
		Password:          types.StringValue(d.Security.Password),
		DisableCommands:   tools.StringSliceToSet(d.Security.DisableCommands),
		MaxClients:        types.Int64Value(tools.StringToInt64(d.Limits.MaxClients)),
		MaxMemory:         types.Int64Value(tools.StringToInt64(d.Limits.MaxMemory)),
		MaxMemoryPolicy:   types.StringValue(string(d.Limits.MaxMemoryPolicy)),
		MaxMemorySamples:  types.Int64Value(tools.StringToInt64(d.Limits.MaxMemorySamples)),
		SlowlogSlowerThan: types.Int64Value(tools.StringToInt64(d.Slowlog.SlowerThan)),
		SlowlogMaxLen:     types.Int64Value(tools.StringToInt64(d.Slowlog.MaxLen)),
		Id:                types.StringValue(settingsID),
	}, nil
}
