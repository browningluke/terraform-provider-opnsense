package monit

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewResource(serviceDefinition),
		generic.NewResource(testDefinition),
		generic.NewResource(alertDefinition),
		generic.NewSingletonResource(settingsDefinition),
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		generic.NewDataSource(serviceDefinition),
		generic.NewDataSource(testDefinition),
		generic.NewDataSource(alertDefinition),
		newSettingsDataSource,
	}
}
