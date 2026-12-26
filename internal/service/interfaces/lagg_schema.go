package interfaces

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/interfaces"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type laggResourceModel struct {
	Device          types.String `tfsdk:"device"`
	Members         types.Set    `tfsdk:"members"`
	PrimaryMember   types.String `tfsdk:"primary_member"`
	Protocol        types.String `tfsdk:"protocol"`
	LacpFastTimeout types.Bool   `tfsdk:"lacp_fast_timeout"`
	UseFlowId       types.Bool   `tfsdk:"use_flowid"`
	HashLayers      types.Set    `tfsdk:"hash_layers"`
	LacpStrict      types.Bool   `tfsdk:"lacp_strict"`
	MTU             types.Int64  `tfsdk:"mtu"`
	Description     types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func laggResourceSchema() schema.Schema {
	// use_flowid and lacp_strict are OPNsense's Default/Yes/No dropdowns: null means Default.
	sysDefaultBool := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{MarkdownDescription: desc + " Unset uses that default.", Optional: true}
	}
	return schema.Schema{
		MarkdownDescription: "LAGG interfaces (Interfaces > Devices > LAGG): link aggregation and failover over several network devices. " +
			"Assign the device with `opnsense_interfaces_assignment` to give it an address; OPNsense refuses to delete a LAGG while it is assigned or used by a VLAN.",
		Attributes: map[string]schema.Attribute{
			"device": computedStr("Device name assigned by OPNsense, e.g. `lagg0`."),
			"members": schema.SetAttribute{
				MarkdownDescription: "Choose the members that will be used for the link aggregation. Takes device names, e.g. `igb0`. A device can be a member of one LAGG only.",
				ElementType:         types.StringType,
				Required:            true,
				Validators:          []validator.Set{setvalidator.SizeAtLeast(1)},
			},
			"primary_member": optStr("This interface will be added first in the lagg making it the primary one. Used with the `failover` protocol; must be one of `members`.", ""),
			"protocol": optStrValidated("The protocol to use, please refer to the documentation for a detailed explanation of the various types available. One of `none`, `lacp`, `failover`, `fec`, `loadbalance` or `roundrobin`.",
				"lacp", stringvalidator.OneOf("none", "lacp", "failover", "fec", "loadbalance", "roundrobin")),
			"lacp_fast_timeout": optBool("Enable lacp fast-timeout on the interface.", false),
			"use_flowid":        sysDefaultBool("Use the RSS hash from the network card if available, otherwise a hash is locally calculated. The default depends on the system tunable in net.link.lagg.default_use_flowid."),
			"hash_layers": func() schema.SetAttribute {
				a := optSetDefault("Set the packet layers to hash for aggregation protocols which load balance. Any of `l2`, `l3` or `l4`.")
				a.Validators = []validator.Set{setvalidator.ValueStringsAre(stringvalidator.OneOf("l2", "l3", "l4"))}
				return a
			}(),
			"lacp_strict": sysDefaultBool("Enable lacp strict compliance on the interface. The default depends on the system tunable in net.link.lagg.lacp.default_strict_mode."),
			"mtu": schema.Int64Attribute{
				MarkdownDescription: "If you leave this field blank, the smallest mtu of this laggs children will be used. Accepts `576` to `65535`.",
				Optional:            true,
				Validators:          []validator.Int64{int64validator.Between(576, 65535)},
			},
			"description": optStr(descrHelp, ""),
			"id":          computedStr("UUID of the LAGG interface."),
		},
	}
}

func boolOrEmpty(v types.Bool) string {
	if v.IsNull() || v.IsUnknown() {
		return ""
	}
	return tools.BoolToString(v.ValueBool())
}

func boolOrNull(s string) types.Bool {
	if s == "" {
		return types.BoolNull()
	}
	return types.BoolValue(tools.StringToBool(s))
}

func convertLaggSchemaToStruct(d *laggResourceModel) (*interfaces.Lagg, error) {
	return &interfaces.Lagg{
		Members:         api.SelectedMapList(tools.SetToStringSlice(d.Members)),
		PrimaryMember:   api.SelectedMap(d.PrimaryMember.ValueString()),
		Protocol:        api.SelectedMap(d.Protocol.ValueString()),
		LACPFastTimeout: tools.BoolToString(d.LacpFastTimeout.ValueBool()),
		UseFlowID:       api.SelectedMap(boolOrEmpty(d.UseFlowId)),
		HashLayers:      api.SelectedMapList(tools.SetToStringSlice(d.HashLayers)),
		LACPStrict:      api.SelectedMap(boolOrEmpty(d.LacpStrict)),
		MTU:             intOrEmpty(d.MTU),
		Description:     d.Description.ValueString(),
	}, nil
}

func convertLaggStructToSchema(d *interfaces.Lagg) (*laggResourceModel, error) {
	return &laggResourceModel{
		Device:          types.StringValue(d.Device),
		Members:         tools.StringSliceToSet(d.Members),
		PrimaryMember:   types.StringValue(string(d.PrimaryMember)),
		Protocol:        types.StringValue(string(d.Protocol)),
		LacpFastTimeout: types.BoolValue(tools.StringToBool(d.LACPFastTimeout)),
		UseFlowId:       boolOrNull(string(d.UseFlowID)),
		HashLayers:      tools.StringSliceToSet(d.HashLayers),
		LacpStrict:      boolOrNull(string(d.LACPStrict)),
		MTU:             tools.StringToInt64Null(d.MTU),
		Description:     types.StringValue(d.Description),
	}, nil
}
