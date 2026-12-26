package auth

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewResource(groupDefinition),
		generic.NewResource(userDefinition),
		generic.NewResource(userApiKeyDefinition),
		newPrivilegeResource,
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		generic.NewDataSource(groupDefinition),
		generic.NewDataSource(userDefinition),
		generic.NewDataSource(userApiKeyDefinition),
		newPrivilegeDataSource,
	}
}
