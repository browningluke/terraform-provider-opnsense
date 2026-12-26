package kea

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// keaOptionEncodings are the payload encodings OPNsense offers for custom options.
var keaOptionEncodings = []string{"hex", "ipv4-address", "ipv6-address", "uint8", "uint16", "uint32", "int32", "boolean", "string", "fqdn"}

// keaOptionResourceModel is shared by opnsense_kea_dhcpv4_option and
// opnsense_kea_dhcpv6_option: both OPNsense models have the same fields.
type keaOptionResourceModel struct {
	Code          types.Int64  `tfsdk:"code"`
	Encoding      types.String `tfsdk:"encoding"`
	Data          types.String `tfsdk:"data"`
	Force         types.Bool   `tfsdk:"force"`
	MatchCode     types.Int64  `tfsdk:"match_code"`
	MatchEncoding types.String `tfsdk:"match_encoding"`
	MatchData     types.String `tfsdk:"match_data"`
	Description   types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

// keaOptionResourceSchema builds the schema for one address family; codes
// validates the option code range (8 bit for DHCPv4, 16 bit for DHCPv6).
func keaOptionResourceSchema(family string, codes validator.Int64) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Custom Kea " + family + " options, referenced by subnets and reservations through their `options` attribute.",

		Attributes: map[string]schema.Attribute{
			"code": schema.Int64Attribute{
				MarkdownDescription: family + " option to offer to the client.",
				Required:            true,
				Validators:          []validator.Int64{codes},
			},
			"encoding": schema.StringAttribute{
				MarkdownDescription: "Choose the encoding type. \"Hex\" supports all encapsulated and structured options generically via payload in hexadecimal byte pairs. One of `hex`, `ipv4-address`, `ipv6-address`, `uint8`, `uint16`, `uint32`, `int32`, `boolean`, `string`, `fqdn`. Defaults to `\"hex\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("hex"),
				Validators:          []validator.String{stringvalidator.OneOf(keaOptionEncodings...)},
			},
			"data": schema.StringAttribute{
				MarkdownDescription: "Payload to send to a client.",
				Required:            true,
			},
			"force": schema.BoolAttribute{
				MarkdownDescription: "Always send the option, also when the client does not ask for it in the parameter request list. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"match_code": schema.Int64Attribute{
				MarkdownDescription: "The server will only send this option if a client first sends the option with this code. Set together with `match_encoding` and `match_data`. `-1` always sends the option. Defaults to `-1`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(-1),
				Validators:          []validator.Int64{int64validator.Any(int64validator.OneOf(-1), codes)},
			},
			"match_encoding": schema.StringAttribute{
				MarkdownDescription: "Encoding used to evaluate the match condition, same values as `encoding`. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
				Validators:          []validator.String{stringvalidator.OneOf(append([]string{""}, keaOptionEncodings...)...)},
			},
			"match_data": schema.StringAttribute{
				MarkdownDescription: "Data to match against the option given by `match_code`. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "You must enter a description here. It is used to reference this option inside reservations and subnets.",
				Required:            true,
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the option.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func dhcpv4OptionResourceSchema() schema.Schema {
	return keaOptionResourceSchema("DHCPv4", int64validator.Between(1, 254))
}

func convertDhcpv4OptionSchemaToStruct(d *keaOptionResourceModel) (*kea.OptionV4, error) {
	return convertKeaOptionSchemaToStruct(d), nil
}

func convertDhcpv4OptionStructToSchema(d *kea.OptionV4) (*keaOptionResourceModel, error) {
	return convertKeaOptionStructToSchema(d), nil
}

// The v4 and v6 option structs have identical fields, so one pair of
// converters works on OptionV4 and the v6 wrappers convert the type.
func convertKeaOptionSchemaToStruct(d *keaOptionResourceModel) *kea.OptionV4 {
	return &kea.OptionV4{
		Code:          api.SelectedMap(tools.Int64ToString(d.Code.ValueInt64())),
		Encoding:      api.SelectedMap(d.Encoding.ValueString()),
		Data:          d.Data.ValueString(),
		Force:         tools.BoolToString(d.Force.ValueBool()),
		MatchCode:     api.SelectedMap(tools.Int64ToStringNegative(d.MatchCode.ValueInt64())),
		MatchEncoding: api.SelectedMap(d.MatchEncoding.ValueString()),
		MatchData:     d.MatchData.ValueString(),
		Description:   d.Description.ValueString(),
	}
}

func convertKeaOptionStructToSchema(d *kea.OptionV4) *keaOptionResourceModel {
	return &keaOptionResourceModel{
		Code:          types.Int64Value(tools.StringToInt64(d.Code.String())),
		Encoding:      types.StringValue(d.Encoding.String()),
		Data:          types.StringValue(d.Data),
		Force:         types.BoolValue(tools.StringToBool(d.Force)),
		MatchCode:     types.Int64Value(tools.StringToInt64(d.MatchCode.String())),
		MatchEncoding: types.StringValue(d.MatchEncoding.String()),
		MatchData:     types.StringValue(d.MatchData),
		Description:   types.StringValue(d.Description),
	}
}
