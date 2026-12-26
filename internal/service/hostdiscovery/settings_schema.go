package hostdiscovery

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/hostdiscovery"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "hostdiscovery_settings"

type settingsResourceModel struct {
	Enabled         types.Bool  `tfsdk:"enabled"`
	Promiscuous     types.Bool  `tfsdk:"promiscuous"`
	Verbose         types.Bool  `tfsdk:"verbose"`
	SkipNetworks    types.Set   `tfsdk:"skip_networks"`
	Expire4Interval types.Int64 `tfsdk:"expire_ipv4_interval"`
	Expire6Interval types.Int64 `tfsdk:"expire_ipv6_interval"`
	Interfaces      types.Set   `tfsdk:"interfaces"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	keepBool := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{MarkdownDescription: desc + " Unset keeps the current value.", Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}}
	}
	keepSet := func(desc string) schema.SetAttribute {
		return schema.SetAttribute{MarkdownDescription: desc + " Unset keeps the current value.", ElementType: types.StringType,
			Optional: true, Computed: true, PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()}}
	}
	expire := schema.Int64Attribute{
		MarkdownDescription: "Remove registrations after a defined number of seconds with a minimum of 3600 (1 hour). " +
			"When unset, addresses will be archived indefinitely and reported when seen again after a longer period of time. " +
			"`-1` means unset in OPNsense. Unset keeps the current value.",
		Optional: true, Computed: true,
		PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
		Validators:    []validator.Int64{int64validator.Any(int64validator.OneOf(-1), int64validator.AtLeast(3600))},
	}
	return schema.Schema{
		MarkdownDescription: "Host discovery settings (Interfaces > Hostwatch > Settings): the hostwatch service records the hosts seen on the network. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + settingsID + "\"`); " +
			"destroying it only removes it from state.",
		// Version 1 matches state written by earlier builds of this resource.
		Version: 1,
		Attributes: map[string]schema.Attribute{
			"enabled":              keepBool("Enable the \"hostwatch\" service to discover network hosts."),
			"promiscuous":          keepBool("Listening for network packets not targeted directly at us."),
			"verbose":              keepBool("Verbosity mode, send more detailed information to the log."),
			"skip_networks":        keepSet("Ignore the selected networks (CIDR)."),
			"expire_ipv4_interval": expire,
			"expire_ipv6_interval": expire,
			"interfaces":           keepSet("Limit host discovery to the interfaces selected here (identifiers such as `lan` or `opt1`). Empty means all interfaces."),
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + settingsID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*hostdiscovery.Settings, error) {
	return &hostdiscovery.Settings{General: hostdiscovery.General{
		Enabled:         tools.BoolToString(d.Enabled.ValueBool()),
		Promiscuous:     tools.BoolToString(d.Promiscuous.ValueBool()),
		Verbose:         tools.BoolToString(d.Verbose.ValueBool()),
		SkipNets:        api.SelectedMapList(tools.SetToStringSlice(d.SkipNetworks)),
		Expire4Interval: tools.Int64ToStringNegative(d.Expire4Interval.ValueInt64()),
		Expire6Interval: tools.Int64ToStringNegative(d.Expire6Interval.ValueInt64()),
		Interface:       api.SelectedMapList(tools.SetToStringSlice(d.Interfaces)),
	}}, nil
}

func convertSettingsStructToSchema(d *hostdiscovery.Settings) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		Enabled:         types.BoolValue(tools.StringToBool(d.General.Enabled)),
		Promiscuous:     types.BoolValue(tools.StringToBool(d.General.Promiscuous)),
		Verbose:         types.BoolValue(tools.StringToBool(d.General.Verbose)),
		SkipNetworks:    tools.StringSliceToSet(d.General.SkipNets),
		Expire4Interval: types.Int64Value(tools.StringToInt64(d.General.Expire4Interval)),
		Expire6Interval: types.Int64Value(tools.StringToInt64(d.General.Expire6Interval)),
		Interfaces:      tools.StringSliceToSet(d.General.Interface),
		Id:              types.StringValue(settingsID),
	}, nil
}
