package core

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewResource(tunableDefinition),
		generic.NewSingletonResource(hasyncDefinition),
		generic.NewSingletonResource(firmwareSettingsDefinition),
		newFirmwarePluginResource,
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		generic.NewDataSource(tunableDefinition),
		newHasyncDataSource,
		generic.NewDataSource(firmwareSettingsDefinition),
	}
}
