package dyndns

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/dyndns"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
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

// dyndnsSettingsID is the fixed ID of the opnsense_dyndns_settings singleton.
const dyndnsSettingsID = "dyndns_settings"

// dyndnsSettingsResourceModel describes the resource data model.
type dyndnsSettingsResourceModel struct {
	Enabled     types.Bool   `tfsdk:"enabled"`
	Verbose     types.Bool   `tfsdk:"verbose"`
	AllowIpv6   types.Bool   `tfsdk:"allow_ipv6"`
	DaemonDelay types.Int64  `tfsdk:"daemon_delay"`
	Backend     types.String `tfsdk:"backend"`

	Id types.String `tfsdk:"id"`
}

func dyndnsSettingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Configure the general Dynamic DNS settings (Services > Dynamic DNS > Settings). Requires the `os-ddclient` plugin.\n\n" +
			"This is a singleton resource: it cannot be created or destroyed, only imported and updated. Import it with the ID `" + dyndnsSettingsID + "`. Removing it from the configuration only removes it from state.",
		Version: 1,

		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether to enable the Dynamic DNS service. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"verbose": schema.BoolAttribute{
				MarkdownDescription: "When enabled, verbose logging is written. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"allow_ipv6": schema.BoolAttribute{
				MarkdownDescription: "Whether IPv6 addresses may be sent to the services. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"daemon_delay": schema.Int64Attribute{
				MarkdownDescription: "Interval in seconds between checks for an address change, between 1 and 86400. Defaults to `300`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(300),
				Validators:          []validator.Int64{int64validator.Between(1, 86400)},
			},
			"backend": schema.StringAttribute{
				MarkdownDescription: "Update backend: `opnsense` (native) or `ddclient`. The available services differ per backend. Defaults to `\"opnsense\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("opnsense"),
				Validators:          []validator.String{stringvalidator.OneOf("opnsense", "ddclient")},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Fixed identifier of the singleton, always `" + dyndnsSettingsID + "`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func dyndnsSettingsDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "Read the general Dynamic DNS settings. Requires the `os-ddclient` plugin.",

		Attributes: map[string]dschema.Attribute{
			"enabled":      dschema.BoolAttribute{MarkdownDescription: "Whether the Dynamic DNS service is enabled.", Computed: true},
			"verbose":      dschema.BoolAttribute{MarkdownDescription: "Whether verbose logging is written.", Computed: true},
			"allow_ipv6":   dschema.BoolAttribute{MarkdownDescription: "Whether IPv6 addresses may be sent to the services.", Computed: true},
			"daemon_delay": dschema.Int64Attribute{MarkdownDescription: "Interval in seconds between checks for an address change.", Computed: true},
			"backend":      dschema.StringAttribute{MarkdownDescription: "Update backend (`opnsense` or `ddclient`).", Computed: true},
			"id":           dschema.StringAttribute{MarkdownDescription: "Fixed identifier, always `" + dyndnsSettingsID + "`.", Computed: true},
		},
	}
}

func convertDyndnsSettingsSchemaToStruct(d *dyndnsSettingsResourceModel) *dyndns.Settings {
	return &dyndns.Settings{
		General: dyndns.General{
			Enabled:     tools.BoolToString(d.Enabled.ValueBool()),
			Verbose:     tools.BoolToString(d.Verbose.ValueBool()),
			AllowIpv6:   tools.BoolToString(d.AllowIpv6.ValueBool()),
			DaemonDelay: tools.Int64ToString(d.DaemonDelay.ValueInt64()),
			Backend:     api.SelectedMap(d.Backend.ValueString()),
		},
	}
}

func convertDyndnsSettingsStructToSchema(d *dyndns.Settings) *dyndnsSettingsResourceModel {
	return &dyndnsSettingsResourceModel{
		Enabled:     types.BoolValue(tools.StringToBool(d.General.Enabled)),
		Verbose:     types.BoolValue(tools.StringToBool(d.General.Verbose)),
		AllowIpv6:   types.BoolValue(tools.StringToBool(d.General.AllowIpv6)),
		DaemonDelay: types.Int64Value(tools.StringToInt64(d.General.DaemonDelay)),
		Backend:     types.StringValue(d.General.Backend.String()),
		Id:          types.StringValue(dyndnsSettingsID),
	}
}
