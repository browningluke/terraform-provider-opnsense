package trafficshaper

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewResource(pipeDefinition),
		generic.NewResource(queueDefinition),
		generic.NewResource(ruleDefinition),
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		generic.NewDataSource(pipeDefinition),
		generic.NewDataSource(queueDefinition),
		generic.NewDataSource(ruleDefinition),
	}
}
