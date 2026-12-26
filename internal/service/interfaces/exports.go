package interfaces

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewResource(assignmentDefinition),
		generic.NewSingletonResource(settingsDefinition),
		generic.NewResource(tapDefinition),
		generic.NewResource(laggDefinition),
		newVipResource,
		newVlanResource,
		newBridgeResource,
		newLoopbackResource,
		newGifResource,
		newGreResource,
		newVxlanResource,
		newNeighborResource,
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		generic.NewDataSource(assignmentDefinition),
		generic.NewDataSource(settingsDefinition),
		generic.NewDataSource(tapDefinition),
		generic.NewDataSource(laggDefinition),
		newVipDataSource,
		newVlanDataSource,
		newBridgeDataSource,
		newLoopbackDataSource,
		newGifDataSource,
		newGreDataSource,
		newVxlanDataSource,
		newNeighborDataSource,
		newOverviewInterfaceDataSource,
		newOverviewAllDataSource,
	}
}
