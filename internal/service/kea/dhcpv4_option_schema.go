package kea

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/kea"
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

// keaOptionEncodings are the payload encodings Kea accepts for custom options.
var keaOptionEncodings = []string{"hex", "ipv4-address", "ipv6-address", "uint8", "uint16", "uint32", "int32", "boolean", "string", "fqdn"}

// dhcpv4OptionResourceModel describes the resource data model.
type dhcpv4OptionResourceModel struct {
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

func dhcpv4OptionResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Custom Kea DHCPv4 options (Services > Kea DHCP > Kea DHCPv4 > Options). Subnets and reservations can reference them by ID once they support it.",
		Version:             1,

		Attributes: map[string]schema.Attribute{
			"code": schema.Int64Attribute{
				MarkdownDescription: "DHCPv4 option code to offer to the client, e.g. `43` (vendor specific information).",
				Required:            true,
				Validators:          []validator.Int64{int64validator.Between(1, 254)},
			},
			"encoding": schema.StringAttribute{
				MarkdownDescription: "Encoding of `data`: `hex`, `ipv4-address`, `ipv6-address`, `uint8`, `uint16`, `uint32`, `int32`, `boolean`, `string` or `fqdn`. `hex` supports all encapsulated and structured options generically via a payload of hexadecimal byte pairs. Defaults to `\"hex\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("hex"),
				Validators:          []validator.String{stringvalidator.OneOf(keaOptionEncodings...)},
			},
			"data": schema.StringAttribute{
				MarkdownDescription: "Payload to send to the client, in the format given by `encoding`.",
				Required:            true,
			},
			"force": schema.BoolAttribute{
				MarkdownDescription: "When enabled, the option is always sent, also when the client does not ask for it in the parameter request list. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"match_code": schema.Int64Attribute{
				MarkdownDescription: "Only send this option when the client first sends this option code. Must be set together with `match_encoding` and `match_data`. Set to `-1` to always send the option. Defaults to `-1`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(-1),
				Validators: []validator.Int64{
					int64validator.Any(int64validator.OneOf(-1), int64validator.Between(1, 254)),
				},
			},
			"match_encoding": schema.StringAttribute{
				MarkdownDescription: "Encoding used to evaluate the match condition (same values as `encoding`).",
				Optional:            true,
				Validators:          []validator.String{stringvalidator.OneOf(keaOptionEncodings...)},
			},
			"match_data": schema.StringAttribute{
				MarkdownDescription: "Data to match against the option given by `match_code`.",
				Optional:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Unique description, used to reference this option inside subnets and reservations.",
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

func dhcpv4OptionDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "Custom Kea DHCPv4 options (Services > Kea DHCP > Kea DHCPv4 > Options).",

		Attributes: map[string]dschema.Attribute{
			"id":             dschema.StringAttribute{MarkdownDescription: "UUID of the option.", Required: true},
			"code":           dschema.Int64Attribute{MarkdownDescription: "DHCPv4 option code to offer to the client.", Computed: true},
			"encoding":       dschema.StringAttribute{MarkdownDescription: "Encoding of `data`.", Computed: true},
			"data":           dschema.StringAttribute{MarkdownDescription: "Payload to send to the client.", Computed: true},
			"force":          dschema.BoolAttribute{MarkdownDescription: "Whether the option is always sent.", Computed: true},
			"match_code":     dschema.Int64Attribute{MarkdownDescription: "Option code the client must send first (`-1` when unset).", Computed: true},
			"match_encoding": dschema.StringAttribute{MarkdownDescription: "Encoding used to evaluate the match condition.", Computed: true},
			"match_data":     dschema.StringAttribute{MarkdownDescription: "Data to match against the option given by `match_code`.", Computed: true},
			"description":    dschema.StringAttribute{MarkdownDescription: "Unique description of the option.", Computed: true},
		},
	}
}

func convertDhcpv4OptionSchemaToStruct(d *dhcpv4OptionResourceModel) (*kea.OptionV4, error) {
	return &kea.OptionV4{
		Code:          api.SelectedMap(tools.Int64ToString(d.Code.ValueInt64())),
		Encoding:      api.SelectedMap(d.Encoding.ValueString()),
		Data:          d.Data.ValueString(),
		Force:         tools.BoolToString(d.Force.ValueBool()),
		MatchCode:     api.SelectedMap(tools.Int64ToStringNegative(d.MatchCode.ValueInt64())),
		MatchEncoding: api.SelectedMap(d.MatchEncoding.ValueString()),
		MatchData:     d.MatchData.ValueString(),
		Description:   d.Description.ValueString(),
	}, nil
}

func convertDhcpv4OptionStructToSchema(d *kea.OptionV4) (*dhcpv4OptionResourceModel, error) {
	encoding := d.Encoding.String()
	if encoding == "" {
		encoding = "hex"
	}
	return &dhcpv4OptionResourceModel{
		Code:          tools.StringToInt64Null(d.Code.String()),
		Encoding:      types.StringValue(encoding),
		Data:          types.StringValue(d.Data),
		Force:         types.BoolValue(tools.StringToBool(d.Force)),
		MatchCode:     types.Int64Value(tools.StringToInt64(d.MatchCode.String())),
		MatchEncoding: tools.StringOrNull(d.MatchEncoding.String()),
		MatchData:     tools.StringOrNull(d.MatchData),
		Description:   types.StringValue(d.Description),
	}, nil
}
