package interfaces

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		newAssignmentResource,
		newGlobalSettingsResource,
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
		newAssignmentDataSource,
		newGlobalSettingsDataSource,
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
