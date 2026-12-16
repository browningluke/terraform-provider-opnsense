package kea

import (
	"context"
	"strings"

	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Helpers for the DHCPv4 option data attributes shared by subnets and
// reservations. Static routes are stored as "dest,router;dest,router" and
// classless static routes as "net - router,net - router".

func reservationStringSet(description string) schema.SetAttribute {
	return schema.SetAttribute{
		MarkdownDescription: description + " Defaults to `[]`.",
		Optional:            true,
		Computed:            true,
		ElementType:         types.StringType,
		Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
	}
}

// setOrEmpty converts a string set, treating null/unknown as empty.
func setOrEmpty(set types.Set) []string {
	if set.IsNull() || set.IsUnknown() {
		return []string{}
	}
	return tools.SetToStringSlice(set)
}

func staticRoutesToString(set types.Set) string {
	if set.IsNull() || set.IsUnknown() {
		return ""
	}
	var routes []staticRouteModel
	set.ElementsAs(context.Background(), &routes, false)
	pieces := make([]string, 0, len(routes))
	for _, route := range routes {
		pieces = append(pieces, route.DestinationIp.ValueString()+","+route.RouterIp.ValueString())
	}
	return strings.Join(pieces, ";")
}

func staticRoutesFromString(s string) types.Set {
	routes := []staticRouteModel{}
	for _, item := range strings.Split(s, ";") {
		parts := strings.Split(item, ",")
		if len(parts) != 2 {
			continue
		}
		routes = append(routes, staticRouteModel{
			DestinationIp: types.StringValue(parts[0]),
			RouterIp:      types.StringValue(parts[1]),
		})
	}
	v, _ := types.SetValueFrom(context.Background(), types.ObjectType{AttrTypes: keaStaticRouteTypes}, routes)
	return v
}

func classlessStaticRoutesToString(set types.Set) string {
	if set.IsNull() || set.IsUnknown() {
		return ""
	}
	var routes []classlessStaticRouteModel
	set.ElementsAs(context.Background(), &routes, false)
	pieces := make([]string, 0, len(routes))
	for _, route := range routes {
		pieces = append(pieces, route.DestinationNetwork.ValueString()+" - "+route.RouterIp.ValueString())
	}
	return strings.Join(pieces, ",")
}

func classlessStaticRoutesFromString(s string) types.Set {
	routes := []classlessStaticRouteModel{}
	for _, item := range strings.Split(s, ",") {
		parts := strings.SplitN(item, "-", 2)
		if len(parts) != 2 {
			continue
		}
		routes = append(routes, classlessStaticRouteModel{
			DestinationNetwork: types.StringValue(strings.TrimSpace(parts[0])),
			RouterIp:           types.StringValue(strings.TrimSpace(parts[1])),
		})
	}
	v, _ := types.SetValueFrom(context.Background(), types.ObjectType{AttrTypes: keaClasslessStaticRouteTypes}, routes)
	return v
}

// int64OrUnset converts an optional number where -1 means unset. A value that
// is still unknown (not configured, nothing in state yet) is also sent as
// unset, so OPNsense applies its default.
func int64OrUnset(v types.Int64) string {
	if v.IsUnknown() || v.IsNull() {
		return ""
	}
	return tools.Int64ToStringNegative(v.ValueInt64())
}
