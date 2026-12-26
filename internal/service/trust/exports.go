package trust

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewResource(caDefinition),
		generic.NewResource(certDefinition),
		generic.NewSingletonResource(settingsDefinition),
		generic.NewResource(crlDefinition),
	}
}

func DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		generic.NewDataSource(caDefinition),
		generic.NewDataSource(certDefinition),
		generic.NewDataSource(settingsDefinition),
		generic.NewDataSource(crlDefinition),
	}
}
