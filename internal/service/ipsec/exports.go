package ipsec

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewResource(authLocalDefinition),
		generic.NewResource(authRemoteDefinition),
		generic.NewResource(childDefinition),
		generic.NewResource(connectionDefinition),
		generic.NewResource(pskDefinition),
		generic.NewResource(vtiDefinition),
		generic.NewResource(poolDefinition),
		generic.NewResource(keyPairDefinition),
		generic.NewResource(manualSpdDefinition),
		generic.NewSingletonResource(settingsDefinition),
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		generic.NewDataSource(connectionDefinition),
		generic.NewDataSource(authLocalDefinition),
		generic.NewDataSource(authRemoteDefinition),
		generic.NewDataSource(childDefinition),
		generic.NewDataSource(pskDefinition),
		generic.NewDataSource(vtiDefinition),
		generic.NewDataSource(poolDefinition),
		generic.NewDataSource(keyPairDefinition),
		generic.NewDataSource(manualSpdDefinition),
		generic.NewDataSource(settingsDefinition),
	}
}
