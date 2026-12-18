package quagga

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type bgpRedistributionResourceModel struct {
	Enabled        types.Bool   `tfsdk:"enabled"`
	Description    types.String `tfsdk:"description"`
	Redistribute   types.String `tfsdk:"redistribute"`
	LinkedRouteMap types.String `tfsdk:"route_map"`

	Id types.String `tfsdk:"id"`
}

func bgpRedistributionResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Redistributes routes from another source into BGP (Routing > BGP > Redistribution). Requires the `os-frr` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable this redistribution. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "An optional description. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"redistribute": schema.StringAttribute{
				MarkdownDescription: "The route source to redistribute: one of `connected`, `kernel`, `ospf`, `rip`, `static`.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("connected", "kernel", "ospf", "rip", "static"),
				},
			},
			"route_map": schema.StringAttribute{
				MarkdownDescription: "ID of an `opnsense_quagga_bgp_routemap` to filter the redistributed routes. Defaults to `\"\"` (none).",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the redistribution.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertBGPRedistributionSchemaToStruct(d *bgpRedistributionResourceModel) (*quagga.BGPRedistribution, error) {
	return &quagga.BGPRedistribution{
		Enabled:        tools.BoolToString(d.Enabled.ValueBool()),
		Description:    d.Description.ValueString(),
		Redistribute:   api.SelectedMap(d.Redistribute.ValueString()),
		LinkedRouteMap: api.SelectedMap(d.LinkedRouteMap.ValueString()),
	}, nil
}

func convertBGPRedistributionStructToSchema(d *quagga.BGPRedistribution) (*bgpRedistributionResourceModel, error) {
	return &bgpRedistributionResourceModel{
		Enabled:        types.BoolValue(tools.StringToBool(d.Enabled)),
		Description:    types.StringValue(d.Description),
		Redistribute:   types.StringValue(d.Redistribute.String()),
		LinkedRouteMap: types.StringValue(d.LinkedRouteMap.String()),
	}, nil
}
