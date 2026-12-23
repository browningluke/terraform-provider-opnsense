package acmeclient

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewSingletonResource(settingsDefinition),
		generic.NewResource(accountDefinition),
		generic.NewResource(validationDefinition),
		generic.NewResource(actionDefinition),
		generic.NewResource(certificateDefinition),
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		generic.NewDataSource(settingsDefinition),
		generic.NewDataSource(accountDefinition),
		generic.NewDataSource(validationDefinition),
		generic.NewDataSource(actionDefinition),
		generic.NewDataSource(certificateDefinition),
	}
}
