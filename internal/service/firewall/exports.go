package firewall

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewSingletonResource(sourceNatSettingsDefinition),
		newAliasResource,
		generic.NewSingletonResource(aliasGeoIPSettingsDefinition),
		newCategoryResource,
		newFilterResource,
		newGroupResource,
		newNptResource,
		generic.NewResource(natDefinition),
		newNATOneToOneResource,
		newNATPortForwardResource,
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		generic.NewDataSource(sourceNatSettingsDefinition),
		newAliasDataSource,
		generic.NewDataSource(aliasGeoIPSettingsDefinition),
		newCategoryDataSource,
		newFilterDataSource,
		newGroupDataSource,
		newNptDataSource,
		generic.NewDataSource(natDefinition),
		newNATOneToOneDataSource,
		newNATPortForwardDataSource,
	}
}
