package caddy

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewSingletonResource(settingsDefinition),
		generic.NewResource(accessListDefinition),
		generic.NewResource(basicAuthDefinition),
		generic.NewResource(headerDefinition),
		generic.NewResource(domainDefinition),
		generic.NewResource(subdomainDefinition),
		generic.NewResource(handlerDefinition),
		generic.NewResource(openvpnStaticKeyDefinition),
		generic.NewResource(layer4RouteDefinition),
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		generic.NewDataSource(settingsDefinition),
		generic.NewDataSource(accessListDefinition),
		generic.NewDataSource(basicAuthDefinition),
		generic.NewDataSource(headerDefinition),
		generic.NewDataSource(domainDefinition),
		generic.NewDataSource(subdomainDefinition),
		generic.NewDataSource(handlerDefinition),
		generic.NewDataSource(openvpnStaticKeyDefinition),
		generic.NewDataSource(layer4RouteDefinition),
	}
}
