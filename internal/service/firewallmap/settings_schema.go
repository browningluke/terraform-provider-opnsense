package firewallmap

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/firewallmap"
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

const settingsID = "firewallmap_settings"

type settingsResourceModel struct {
	GeolocationProvider types.String `tfsdk:"geolocation_provider"`
	DiscoverExternalIP  types.Bool   `tfsdk:"discover_external_ip"`
	Latitude            types.String `tfsdk:"latitude"`
	Longitude           types.String `tfsdk:"longitude"`
	IPv6Home            types.String `tfsdk:"ipv6_home"`
	CrowdSec            types.Bool   `tfsdk:"crowdsec"`
	ThreatLists         types.Set    `tfsdk:"threat_lists"`
	CountrySets         types.Set    `tfsdk:"country_sets"`
	OperationalSets     types.Set    `tfsdk:"operational_sets"`
	CARPBackupView      types.String `tfsdk:"carp_backup_view"`
	RankingProfile      types.String `tfsdk:"ranking_profile"`
	RecordThreats       types.Bool   `tfsdk:"record_threats"`
	BlocklistAliases    types.Bool   `tfsdk:"blocklist_aliases"`
	AuditLog            types.Bool   `tfsdk:"audit_log"`
	UpdateDays          types.Int64  `tfsdk:"update_days"`
	IntervalMin         types.Int64  `tfsdk:"interval_min"`
	IntervalMax         types.Int64  `tfsdk:"interval_max"`
	HelperMemory        types.Int64  `tfsdk:"helper_memory"`
	MaxFlows            types.Int64  `tfsdk:"max_flows"`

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
	keepInt := func(desc string, v ...validator.Int64) schema.Int64Attribute {
		return schema.Int64Attribute{MarkdownDescription: desc + keep, Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}, Validators: v}
	}
	keepSet := func(desc string) schema.SetAttribute {
		return schema.SetAttribute{MarkdownDescription: desc + keep, ElementType: types.StringType, Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()}}
	}
	return schema.Schema{
		MarkdownDescription: "Firewall Map+ settings (Reporting > Firewall Map > Settings). Requires the third-party `os-firewall-map` plugin from the " +
			"[DashboardPlus package repository](https://github.com/claudioguareschi/opnsense-dashboard-plus), which is not part of the official OPNsense plugins. " +
			"The MaxMind and AbuseIPDB keys and the custom ranking profiles are not managed. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + settingsID + "\"`); " +
			"destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"geolocation_provider": keepString("Geolocation database: `auto` (MaxMind with a key, otherwise DB-IP Lite), `maxmind` (MaxMind GeoLite2, free), "+
				"`maxmind_paid` (MaxMind GeoIP2 City, paid subscription) or `dbip` (DB-IP Lite, no key).",
				stringvalidator.OneOf("auto", "maxmind", "maxmind_paid", "dbip")),
			"discover_external_ip": keepBool("Discover the firewall's external IP address to place it on the map."),
			"latitude":             keepString("Home latitude. Empty to locate the firewall automatically."),
			"longitude":            keepString("Home longitude. Empty to locate the firewall automatically."),
			"ipv6_home": keepString("IPv6 home: `auto` (separate only when IPv6 is located elsewhere) or `ipv4` (same as IPv4).",
				stringvalidator.OneOf("auto", "ipv4")),
			"crowdsec":         keepBool("Read CrowdSec's bans (reason, origin, end) from its decision stream, and count its ban tables as threat lists."),
			"threat_lists":     keepSet("pf tables (blocklist aliases and the curated `FWMAP_*` feeds) that count as threat lists. Empty for automatic."),
			"country_sets":     keepSet("GeoIP alias tables that describe remotes by country."),
			"operational_sets": keepSet("pf tables that describe remotes by operational meaning; never counted as threats."),
			"carp_backup_view": keepString("On a CARP backup: `mirror` the master's synchronized connections on the map, or show only this firewall's traffic (`own`).",
				stringvalidator.OneOf("mirror", "own")),
			"ranking_profile": keepString("UUID of the active ranking profile, which decides how the collector ranks flows for every viewer.",
				stringvalidator.LengthAtLeast(1)),
			"record_threats":    keepBool("Keep threat history even with the map closed."),
			"blocklist_aliases": keepBool("Create `FWMAP_*` aliases for the chosen curated feeds and the AbuseIPDB blacklist (aliases only, no rules)."),
			"audit_log":         keepBool("Log administrator actions (investigations, threat statuses, snapshots) in the plugin's log."),
			"update_days":       keepInt("Days between geolocation database and feed downloads.", int64validator.Between(1, 31)),
			"interval_min":      keepInt("Lower bound of the adaptive sampling interval, in seconds.", int64validator.Between(2, 300)),
			"interval_max":      keepInt("Upper bound of the adaptive sampling interval, in seconds.", int64validator.Between(2, 300)),
			"helper_memory":     keepInt("Collector memory budget in MiB. `-1` for automatic (5% of physical memory, capped at 1024 MiB).", int64validator.Any(int64validator.OneOf(-1), int64validator.Between(64, 16384))),
			"max_flows":         keepInt("Ranked flows per sample shown on the map.", int64validator.Between(25, 1000)),
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + settingsID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*firewallmap.SettingsGeneral, error) {
	return &firewallmap.SettingsGeneral{
		Provider:           api.SelectedMap(d.GeolocationProvider.ValueString()),
		DiscoverExternalIp: tools.BoolToString(d.DiscoverExternalIP.ValueBool()),
		Latitude:           d.Latitude.ValueString(),
		Longitude:          d.Longitude.ValueString(),
		Ipv6Home:           api.SelectedMap(d.IPv6Home.ValueString()),
		Crowdsec:           tools.BoolToString(d.CrowdSec.ValueBool()),
		ThreatLists:        api.SelectedMapList(tools.SetToStringSlice(d.ThreatLists)),
		CountrySets:        api.SelectedMapList(tools.SetToStringSlice(d.CountrySets)),
		OperationalSets:    api.SelectedMapList(tools.SetToStringSlice(d.OperationalSets)),
		CarpBackupView:     api.SelectedMap(d.CARPBackupView.ValueString()),
		RankingProfile:     api.SelectedMap(d.RankingProfile.ValueString()),
		RecordThreats:      tools.BoolToString(d.RecordThreats.ValueBool()),
		BlocklistAliases:   tools.BoolToString(d.BlocklistAliases.ValueBool()),
		AuditLog:           tools.BoolToString(d.AuditLog.ValueBool()),
		UpdateDays:         tools.Int64ToString(d.UpdateDays.ValueInt64()),
		IntervalMin:        tools.Int64ToString(d.IntervalMin.ValueInt64()),
		IntervalMax:        tools.Int64ToString(d.IntervalMax.ValueInt64()),
		HelperMemory:       tools.Int64ToStringNegative(d.HelperMemory.ValueInt64()),
		MaxFlows:           tools.Int64ToString(d.MaxFlows.ValueInt64()),
	}, nil
}

func convertSettingsStructToSchema(d *firewallmap.SettingsGeneral) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		GeolocationProvider: types.StringValue(d.Provider.String()),
		DiscoverExternalIP:  types.BoolValue(tools.StringToBool(d.DiscoverExternalIp)),
		Latitude:            types.StringValue(d.Latitude),
		Longitude:           types.StringValue(d.Longitude),
		IPv6Home:            types.StringValue(d.Ipv6Home.String()),
		CrowdSec:            types.BoolValue(tools.StringToBool(d.Crowdsec)),
		ThreatLists:         tools.StringSliceToSet(d.ThreatLists),
		CountrySets:         tools.StringSliceToSet(d.CountrySets),
		OperationalSets:     tools.StringSliceToSet(d.OperationalSets),
		CARPBackupView:      types.StringValue(d.CarpBackupView.String()),
		RankingProfile:      types.StringValue(d.RankingProfile.String()),
		RecordThreats:       types.BoolValue(tools.StringToBool(d.RecordThreats)),
		BlocklistAliases:    types.BoolValue(tools.StringToBool(d.BlocklistAliases)),
		AuditLog:            types.BoolValue(tools.StringToBool(d.AuditLog)),
		UpdateDays:          types.Int64Value(tools.StringToInt64(d.UpdateDays)),
		IntervalMin:         types.Int64Value(tools.StringToInt64(d.IntervalMin)),
		IntervalMax:         types.Int64Value(tools.StringToInt64(d.IntervalMax)),
		HelperMemory:        types.Int64Value(tools.StringToInt64(d.HelperMemory)),
		MaxFlows:            types.Int64Value(tools.StringToInt64(d.MaxFlows)),
		Id:                  types.StringValue(settingsID),
	}, nil
}
