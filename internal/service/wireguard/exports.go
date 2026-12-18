package wireguard

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewResource(clientDefinition),
		newKeyPairResource,
		newPskResource,
		generic.NewResource(serverDefinition),
		generic.NewSingletonResource(settingsDefinition),
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		generic.NewDataSource(clientDefinition),
		generic.NewDataSource(serverDefinition),
		generic.NewDataSource(settingsDefinition),
	}
}
