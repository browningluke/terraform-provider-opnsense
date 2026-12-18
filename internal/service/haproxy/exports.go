package haproxy

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewResource(serverDefinition),
		generic.NewResource(backendDefinition),
		generic.NewResource(conditionDefinition),
		generic.NewResource(ruleDefinition),
		generic.NewResource(frontendDefinition),
		newFrontendRulesResource,
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{}
}
