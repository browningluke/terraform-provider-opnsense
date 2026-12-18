package quagga

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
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

const bgpID = "quagga_bgp"

type bgpResourceModel struct {
	Enabled            types.Bool   `tfsdk:"enabled"`
	ASNumber           types.String `tfsdk:"as_number"`
	Distance           types.Int64  `tfsdk:"distance"`
	RouterID           types.String `tfsdk:"router_id"`
	Graceful           types.Bool   `tfsdk:"graceful"`
	NetworkImportCheck types.Bool   `tfsdk:"network_import_check"`
	EnforceFirstAS     types.Bool   `tfsdk:"enforce_first_as"`
	LogNeighborChanges types.Bool   `tfsdk:"log_neighbor_changes"`
	Networks           types.Set    `tfsdk:"networks"`
	BestPath           types.Set    `tfsdk:"best_path"`
	MaximumPaths       types.Int64  `tfsdk:"maximum_paths"`
	MaximumPathsIBGP   types.Int64  `tfsdk:"maximum_paths_ibgp"`

	Id types.String `tfsdk:"id"`
}

func bgpResourceSchema() schema.Schema {
	keepBool := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{MarkdownDescription: desc + " Unset keeps the current value.", Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}}
	}
	keepString := func(desc string) schema.StringAttribute {
		return schema.StringAttribute{MarkdownDescription: desc + " Unset keeps the current value.", Optional: true, Computed: true,
			PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}
	}
	keepInt := func(desc string) schema.Int64Attribute {
		return schema.Int64Attribute{MarkdownDescription: desc + " `-1` leaves it empty. Unset keeps the current value.", Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}}
	}
	keepSet := func(desc string) schema.SetAttribute {
		return schema.SetAttribute{MarkdownDescription: desc + " Unset keeps the current value.", ElementType: types.StringType, Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()}}
	}
	bestPath := keepSet("BGP best-path selection options.")
	bestPath.Validators = []validator.Set{setvalidator.ValueStringsAre(stringvalidator.OneOf(
		"as-path confed", "as-path multipath-relax", "compare-routerid", "peer-type multipath-relax", "aigp", "med missing-as-worst",
	))}

	return schema.Schema{
		MarkdownDescription: "Quagga BGP general settings (Routing > BGP > General). Requires the `os-frr` plugin. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + bgpID + "\"`); " +
			"destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"enabled":              keepBool("Enable the BGP daemon."),
			"as_number":            keepString("The local AS number, e.g. `\"65000\"`."),
			"distance":             keepInt("Administrative distance for BGP routes (1 to 255)."),
			"router_id":            keepString("The router ID in dotted-decimal notation. Empty uses the highest interface address."),
			"graceful":             keepBool("Preserve routes during a planned BGP restart (graceful restart)."),
			"network_import_check": keepBool("Only advertise `networks` that are present in the routing table."),
			"enforce_first_as":     keepBool("Require the first AS in a received AS_PATH to be the peer's AS."),
			"log_neighbor_changes": keepBool("Log neighbor state changes."),
			"networks":             keepSet("Networks to originate and advertise, in CIDR notation."),
			"best_path":            bestPath,
			"maximum_paths":        keepInt("Maximum number of equal-cost eBGP paths to install (multipath)."),
			"maximum_paths_ibgp":   keepInt("Maximum number of equal-cost iBGP paths to install (multipath)."),
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + bgpID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertBGPSchemaToStruct(d *bgpResourceModel) (*quagga.QuaggaBGP, error) {
	return &quagga.QuaggaBGP{
		Enabled:            tools.BoolToString(d.Enabled.ValueBool()),
		ASNumber:           d.ASNumber.ValueString(),
		Distance:           tools.Int64ToStringNegative(d.Distance.ValueInt64()),
		RouterID:           d.RouterID.ValueString(),
		Graceful:           tools.BoolToString(d.Graceful.ValueBool()),
		NetworkImportCheck: tools.BoolToString(d.NetworkImportCheck.ValueBool()),
		EnforceFirstAS:     tools.BoolToString(d.EnforceFirstAS.ValueBool()),
		LogNeighborChanges: tools.BoolToString(d.LogNeighborChanges.ValueBool()),
		Networks:           api.SelectedMapList(tools.SetToStringSlice(d.Networks)),
		BestPath:           api.SelectedMapList(tools.SetToStringSlice(d.BestPath)),
		MaximumPaths:       tools.Int64ToStringNegative(d.MaximumPaths.ValueInt64()),
		MaximumPathsIBGP:   tools.Int64ToStringNegative(d.MaximumPathsIBGP.ValueInt64()),
	}, nil
}

func convertBGPStructToSchema(d *quagga.QuaggaBGP) (*bgpResourceModel, error) {
	return &bgpResourceModel{
		Enabled:            types.BoolValue(tools.StringToBool(d.Enabled)),
		ASNumber:           types.StringValue(d.ASNumber),
		Distance:           types.Int64Value(tools.StringToInt64(d.Distance)),
		RouterID:           types.StringValue(d.RouterID),
		Graceful:           types.BoolValue(tools.StringToBool(d.Graceful)),
		NetworkImportCheck: types.BoolValue(tools.StringToBool(d.NetworkImportCheck)),
		EnforceFirstAS:     types.BoolValue(tools.StringToBool(d.EnforceFirstAS)),
		LogNeighborChanges: types.BoolValue(tools.StringToBool(d.LogNeighborChanges)),
		Networks:           tools.StringSliceToSet(d.Networks),
		BestPath:           tools.StringSliceToSet(d.BestPath),
		MaximumPaths:       types.Int64Value(tools.StringToInt64(d.MaximumPaths)),
		MaximumPathsIBGP:   types.Int64Value(tools.StringToInt64(d.MaximumPathsIBGP)),
		Id:                 types.StringValue(bgpID),
	}, nil
}
