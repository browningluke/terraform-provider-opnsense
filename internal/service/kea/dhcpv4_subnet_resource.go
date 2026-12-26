package kea

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// dhcpv4SubnetDefinition is opnsense_kea_dhcpv4_subnet; the generic package supplies the
// Terraform lifecycle for both the resource and the data source.
var dhcpv4SubnetDefinition = generic.Definition[kea.SubnetV4, dhcpv4SubnetResourceModel]{
	ServiceName: "kea",
	TypeName:    "dhcpv4_subnet",

	ResourceSchema:   dhcpv4SubnetResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(dhcpv4SubnetResourceSchema(), "id"),

	FromModel: convertDhcpv4SubnetSchemaToStruct,
	ToModel:   convertDhcpv4SubnetStructToSchema,

	GetID: func(m *dhcpv4SubnetResourceModel) types.String { return m.Id },
	SetID: func(m *dhcpv4SubnetResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, r *kea.SubnetV4) (string, error) {
		return c.Kea().AddSubnetV4(ctx, r)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*kea.SubnetV4, error) {
		return c.Kea().GetSubnetV4(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, r *kea.SubnetV4) error {
		return c.Kea().UpdateSubnetV4(ctx, id, r)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Kea().DeleteSubnetV4(ctx, id)
	},
	UpgradeState: upgradeDhcpv4SubnetState,
}

// upgradeDhcpv4SubnetState migrates schema v0, where domain_search was a set.
func upgradeDhcpv4SubnetState(ctx context.Context) map[int64]resource.StateUpgrader {
	schemaV0 := dhcpv4SubnetResourceSchemaV0()
	return map[int64]resource.StateUpgrader{
		0: {
			PriorSchema: &schemaV0,
			StateUpgrader: func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
				var oldState dhcpv4SubnetResourceModelV0
				resp.Diagnostics.Append(req.State.Get(ctx, &oldState)...)
				if resp.Diagnostics.HasError() {
					return
				}

				newState := &dhcpv4SubnetResourceModel{
					Subnet:            oldState.Subnet,
					Pools:             oldState.Pools,
					ValidLifetime:     types.Int64Null(),
					MatchClientId:     oldState.MatchClientId,
					AutoCollect:       oldState.AutoCollect,
					Routers:           oldState.Routers,
					StaticRoutes:      oldState.StaticRoutes,
					DomainNameServers: oldState.DomainNameServers,
					DomainName:        oldState.DomainName,
					DomainSearch:      tools.StringSliceToList(tools.SetToStringSlice(oldState.DomainSearch)),
					NTPServers:        oldState.NTPServers,
					TimeServers:       oldState.TimeServers,
					NextServer:        oldState.NextServer,
					TFTPServer:        oldState.TFTPServer,
					TFTPBootfile:      oldState.TFTPBootfile,
					Description:       oldState.Description,
					Id:                oldState.Id,

					Options:               types.SetNull(types.StringType),
					Allocator:             types.StringNull(),
					PingCheck:             types.BoolNull(),
					Interface:             types.StringNull(),
					MatchCode:             types.Int64Null(),
					MatchEncoding:         types.StringNull(),
					MatchData:             types.StringNull(),
					SubnetId:              types.Int64Null(),
					ClasslessStaticRoutes: types.SetNull(types.ObjectType{AttrTypes: keaClasslessStaticRouteTypes}),
					V6OnlyPreferred:       types.Int64Null(),
					V4Dnr:                 types.StringNull(),
					subnetDdnsModel:       subnetDdnsNull(),
				}
				resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
			},
		},
	}
}
