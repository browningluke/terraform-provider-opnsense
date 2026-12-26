package diagnostics

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewSingletonResource(netflowDefinition),
		generic.NewSingletonResource(systemHealthDefinition),
		generic.NewResource(logTemplateDefinition),
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		newInterfaceDataSource,
		newInterfaceAllDataSource,
		generic.NewDataSource(systemHealthDefinition),
		generic.NewDataSource(logTemplateDefinition),
	}
}
