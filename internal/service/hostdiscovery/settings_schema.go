package hostdiscovery

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/hostdiscovery"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// serviceSettingsID is the fixed ID of the opnsense_hostdiscovery_settings singleton.
const serviceSettingsID = "hostdiscovery_settings"

// serviceSettingsResourceModel describes the resource data model.
type serviceSettingsResourceModel struct {
	Enabled         types.Bool  `tfsdk:"enabled"`
	Promiscuous     types.Bool  `tfsdk:"promiscuous"`
	Verbose         types.Bool  `tfsdk:"verbose"`
	SkipNetworks    types.Set   `tfsdk:"skip_networks"`
	Expire4Interval types.Int64 `tfsdk:"expire_ipv4_interval"`
	Expire6Interval types.Int64 `tfsdk:"expire_ipv6_interval"`
	Interfaces      types.Set   `tfsdk:"interfaces"`

	Id types.String `tfsdk:"id"`
}

func serviceSettingsResourceSchema() schema.Schema {
	empty := setdefault.StaticValue(tools.EmptySetValue(types.StringType))
	expire := func(family string) schema.Int64Attribute {
		return schema.Int64Attribute{
			MarkdownDescription: "Seconds after which a discovered " + family + " host that was not seen again is removed, at least 3600. Set to `-1` to use the default. Defaults to `-1`.",
			Optional:            true,
			Computed:            true,
			Default:             int64default.StaticInt64(-1),
			Validators:          []validator.Int64{int64validator.Any(int64validator.OneOf(-1), int64validator.AtLeast(3600))},
		}
	}
	return schema.Schema{
		MarkdownDescription: "Configure host discovery (Hostwatch), which tracks the hosts seen on the network.\n\n" +
			"This is a singleton resource: it cannot be created or destroyed, only imported and updated. Import it with the ID `" + serviceSettingsID + "`. Removing it from the configuration only removes it from state.",
		Version: 1,

		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether to enable host discovery. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"promiscuous": schema.BoolAttribute{
				MarkdownDescription: "When enabled, the interfaces are put in promiscuous mode to see more traffic. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"verbose": schema.BoolAttribute{
				MarkdownDescription: "When enabled, verbose logging is written. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"skip_networks": schema.SetAttribute{
				MarkdownDescription: "Networks (CIDR) to ignore. Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             empty,
			},
			"expire_ipv4_interval": expire("IPv4"),
			"expire_ipv6_interval": expire("IPv6"),
			"interfaces": schema.SetAttribute{
				MarkdownDescription: "Interface identifiers to watch. Defaults to `[]` (all).",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             empty,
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
		MarkdownDescription: "Read the host discovery (Hostwatch) settings.",

		Attributes: map[string]dschema.Attribute{
			"enabled":              dschema.BoolAttribute{MarkdownDescription: "Whether host discovery is enabled.", Computed: true},
			"promiscuous":          dschema.BoolAttribute{MarkdownDescription: "Whether the interfaces are put in promiscuous mode.", Computed: true},
			"verbose":              dschema.BoolAttribute{MarkdownDescription: "Whether verbose logging is written.", Computed: true},
			"skip_networks":        dschema.SetAttribute{MarkdownDescription: "Networks that are ignored.", Computed: true, ElementType: types.StringType},
			"expire_ipv4_interval": dschema.Int64Attribute{MarkdownDescription: "Seconds after which an unseen IPv4 host is removed (`-1` for the default).", Computed: true},
			"expire_ipv6_interval": dschema.Int64Attribute{MarkdownDescription: "Seconds after which an unseen IPv6 host is removed (`-1` for the default).", Computed: true},
			"interfaces":           dschema.SetAttribute{MarkdownDescription: "Interface identifiers that are watched (empty means all).", Computed: true, ElementType: types.StringType},
			"id":                   dschema.StringAttribute{MarkdownDescription: "Fixed identifier, always `" + serviceSettingsID + "`.", Computed: true},
		},
	}
}

func convertServiceSettingsSchemaToStruct(d *serviceSettingsResourceModel) *hostdiscovery.Settings {
	return &hostdiscovery.Settings{
		General: hostdiscovery.General{
			Enabled:         tools.BoolToString(d.Enabled.ValueBool()),
			Promiscuous:     tools.BoolToString(d.Promiscuous.ValueBool()),
			Verbose:         tools.BoolToString(d.Verbose.ValueBool()),
			SkipNets:        api.SelectedMapList(tools.SetToStringSlice(d.SkipNetworks)),
			Expire4Interval: tools.Int64ToStringNegative(d.Expire4Interval.ValueInt64()),
			Expire6Interval: tools.Int64ToStringNegative(d.Expire6Interval.ValueInt64()),
			Interface:       api.SelectedMapList(tools.SetToStringSlice(d.Interfaces)),
		},
	}
}

func convertServiceSettingsStructToSchema(d *hostdiscovery.Settings) *serviceSettingsResourceModel {
	return &serviceSettingsResourceModel{
		Enabled:         types.BoolValue(tools.StringToBool(d.General.Enabled)),
		Promiscuous:     types.BoolValue(tools.StringToBool(d.General.Promiscuous)),
		Verbose:         types.BoolValue(tools.StringToBool(d.General.Verbose)),
		SkipNetworks:    tools.StringSliceToSet(d.General.SkipNets),
		Expire4Interval: types.Int64Value(tools.StringToInt64(d.General.Expire4Interval)),
		Expire6Interval: types.Int64Value(tools.StringToInt64(d.General.Expire6Interval)),
		Interfaces:      tools.StringSliceToSet(d.General.Interface),
		Id:              types.StringValue(serviceSettingsID),
	}
}
