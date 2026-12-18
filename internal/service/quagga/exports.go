package quagga

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewSingletonResource(bgpDefinition),
		generic.NewResource(bgpASPathDefinition),
		generic.NewResource(bgpCommunityListDefinition),
		generic.NewResource(bgpNeighborDefinition),
		generic.NewResource(bgpPrefixListDefinition),
		generic.NewResource(bgpRouteMapDefinition),
		generic.NewResource(bgpRedistributionDefinition),
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		generic.NewDataSource(bgpDefinition),
		generic.NewDataSource(bgpASPathDefinition),
		generic.NewDataSource(bgpCommunityListDefinition),
		generic.NewDataSource(bgpNeighborDefinition),
		generic.NewDataSource(bgpPrefixListDefinition),
		generic.NewDataSource(bgpRouteMapDefinition),
		generic.NewDataSource(bgpRedistributionDefinition),
	}
}
