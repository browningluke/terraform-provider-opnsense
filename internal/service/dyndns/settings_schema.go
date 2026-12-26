package dyndns

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/dyndns"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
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
	const keep = " When unset, Terraform keeps the value configured in OPNsense."
	return schema.Schema{
		MarkdownDescription: "Configure the general Dynamic DNS settings (Services > Dynamic DNS > Settings). Requires the `os-ddclient` plugin.\n\n" +
			"This is a singleton resource: it cannot be created or destroyed, only imported and updated. Import it with the ID `" + dyndnsSettingsID + "`. Removing it from the configuration only removes it from state.",
		// Version 1 matches state written by earlier builds of this resource.
		Version: 1,

		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable ddclient." + keep,
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"verbose": schema.BoolAttribute{
				MarkdownDescription: "Enable verbose logging." + keep,
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"allow_ipv6": schema.BoolAttribute{
				MarkdownDescription: "Allow IPv6 for updates." + keep,
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"daemon_delay": schema.Int64Attribute{
				MarkdownDescription: "Interval in seconds to check for address changes, between 1 and 86400." + keep,
				Optional:            true,
				Computed:            true,
				Validators:          []validator.Int64{int64validator.Between(1, 86400)},
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"backend": schema.StringAttribute{
				MarkdownDescription: "Select the backend to use: `opnsense` (native) or `ddclient`. The available services differ per backend. " +
					"os-ddclient releases after the 26.7 series drop this setting (the installed plugin, os-ddclient or os-dyndns, selects the backend); there it reads back as `\"\"`." + keep,
				Optional:      true,
				Computed:      true,
				Validators:    []validator.String{stringvalidator.OneOf("opnsense", "ddclient")},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Fixed identifier of the singleton, always `" + dyndnsSettingsID + "`.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertDyndnsSettingsSchemaToStruct(d *dyndnsSettingsResourceModel) (*dyndns.General, error) {
	return &dyndns.General{
		Enabled:     tools.BoolToString(d.Enabled.ValueBool()),
		Verbose:     tools.BoolToString(d.Verbose.ValueBool()),
		AllowIpv6:   tools.BoolToString(d.AllowIpv6.ValueBool()),
		DaemonDelay: tools.Int64ToString(d.DaemonDelay.ValueInt64()),
		Backend:     api.SelectedMap(d.Backend.ValueString()),
	}, nil
}

func convertDyndnsSettingsStructToSchema(d *dyndns.General) (*dyndnsSettingsResourceModel, error) {
	return &dyndnsSettingsResourceModel{
		Enabled:     types.BoolValue(tools.StringToBool(d.Enabled)),
		Verbose:     types.BoolValue(tools.StringToBool(d.Verbose)),
		AllowIpv6:   types.BoolValue(tools.StringToBool(d.AllowIpv6)),
		DaemonDelay: types.Int64Value(tools.StringToInt64(d.DaemonDelay)),
		Backend:     types.StringValue(d.Backend.String()),
		Id:          types.StringValue(dyndnsSettingsID),
	}, nil
}
