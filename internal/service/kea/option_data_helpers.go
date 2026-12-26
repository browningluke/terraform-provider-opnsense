package kea

import (
	"context"
	"strings"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Helpers for the attributes added to the existing subnet and reservation
// resources. They are Optional+Computed with no default, so existing
// configurations that don't set them keep the firewall's value.

func keaComputedString(desc string, v ...validator.String) schema.StringAttribute {
	return schema.StringAttribute{MarkdownDescription: desc, Optional: true, Computed: true,
		PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		Validators:    v}
}

func keaComputedList(desc string) schema.ListAttribute {
	return schema.ListAttribute{MarkdownDescription: desc, Optional: true, Computed: true, ElementType: types.StringType,
		PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()}}
}

func keaStaticRoutesAttribute() schema.SetNestedAttribute {
	return schema.SetNestedAttribute{
		MarkdownDescription: "Static routes that the client should install in its routing cache.",
		Optional:            true,
		Computed:            true,
		PlanModifiers:       []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"destination_ip": schema.StringAttribute{MarkdownDescription: "Destination IP address for static route.", Required: true},
				"router_ip":      schema.StringAttribute{MarkdownDescription: "Gateway IP for static route.", Required: true},
			},
		},
	}
}

// OPNsense stores static routes as "dest,router;dest,router".
func staticRoutesToString(set types.Set) string {
	var routes []staticRouteModel
	set.ElementsAs(context.Background(), &routes, false)
	pieces := make([]string, 0, len(routes))
	for _, r := range routes {
		pieces = append(pieces, r.DestinationIp.ValueString()+","+r.RouterIp.ValueString())
	}
	return strings.Join(pieces, ";")
}

func staticRoutesFromString(s string) types.Set {
	routes := []staticRouteModel{}
	for _, item := range strings.Split(s, ";") {
		dest, router, ok := strings.Cut(item, ",")
		if !ok {
			continue
		}
		routes = append(routes, staticRouteModel{DestinationIp: types.StringValue(dest), RouterIp: types.StringValue(router)})
	}
	v, _ := types.SetValueFrom(context.Background(), types.ObjectType{AttrTypes: keaStaticRouteTypes}, routes)
	return v
}

// classlessStaticRouteModel is one option 121 route.
type classlessStaticRouteModel struct {
	DestinationNetwork types.String `tfsdk:"destination_network"`
	RouterIp           types.String `tfsdk:"router_ip"`
}

var keaClasslessStaticRouteTypes = map[string]attr.Type{
	"destination_network": types.StringType,
	"router_ip":           types.StringType,
}

func keaClasslessStaticRoutesAttribute() schema.SetNestedAttribute {
	return schema.SetNestedAttribute{
		MarkdownDescription: "Classless static routes (option 121) that the client should install in its routing cache.",
		Optional:            true,
		Computed:            true,
		PlanModifiers:       []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"destination_network": schema.StringAttribute{
					MarkdownDescription: "Destination network in CIDR notation (e.g. `\"198.51.100.0/24\"`).",
					Required:            true,
				},
				"router_ip": schema.StringAttribute{
					MarkdownDescription: "Gateway IP for the route.",
					Required:            true,
				},
			},
		},
	}
}

// OPNsense stores classless static routes as "net - router,net - router".
func classlessStaticRoutesToString(set types.Set) string {
	var routes []classlessStaticRouteModel
	set.ElementsAs(context.Background(), &routes, false)
	pieces := make([]string, 0, len(routes))
	for _, r := range routes {
		pieces = append(pieces, r.DestinationNetwork.ValueString()+" - "+r.RouterIp.ValueString())
	}
	return strings.Join(pieces, ",")
}

func classlessStaticRoutesFromString(s string) types.Set {
	routes := []classlessStaticRouteModel{}
	for _, item := range strings.Split(s, ",") {
		dest, router, ok := strings.Cut(item, "-")
		if !ok {
			continue
		}
		routes = append(routes, classlessStaticRouteModel{
			DestinationNetwork: types.StringValue(strings.TrimSpace(dest)),
			RouterIp:           types.StringValue(strings.TrimSpace(router)),
		})
	}
	v, _ := types.SetValueFrom(context.Background(), types.ObjectType{AttrTypes: keaClasslessStaticRouteTypes}, routes)
	return v
}

// int64OrUnset sends -1, null and unknown (not configured on create) as "",
// so OPNsense keeps the field empty or assigns it.
func int64OrUnset(v types.Int64) string {
	if v.IsUnknown() || v.IsNull() {
		return ""
	}
	return tools.Int64ToStringNegative(v.ValueInt64())
}

// The client types the fields added after opnsense-go v0.34 as pointers:
// nil (attribute null or unknown, e.g. not set on create) leaves the
// OPNsense value alone, a value (-1 sends "") overwrites it.

func int64Ptr(v types.Int64) *string {
	if v.IsUnknown() || v.IsNull() {
		return nil
	}
	s := tools.Int64ToStringNegative(v.ValueInt64())
	return &s
}

func selectedMapPtr(v types.String) *api.SelectedMap {
	return (*api.SelectedMap)(v.ValueStringPointer())
}

func setPtr(v types.Set) *api.SelectedMapList {
	if v.IsUnknown() || v.IsNull() {
		return nil
	}
	l := api.SelectedMapList(tools.SetToStringSlice(v))
	return &l
}

func classlessStaticRoutesPtr(v types.Set) *string {
	if v.IsUnknown() || v.IsNull() {
		return nil
	}
	s := classlessStaticRoutesToString(v)
	return &s
}

func boolPtr(v types.Bool) *string {
	if v.IsUnknown() || v.IsNull() {
		return nil
	}
	s := tools.BoolToString(v.ValueBool())
	return &s
}

func deref[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}
