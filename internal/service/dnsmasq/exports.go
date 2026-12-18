package dnsmasq

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewResource(hostDefinition),
		generic.NewResource(rangeDefinition),
		generic.NewResource(optionDefinition),
		generic.NewSingletonResource(settingsDefinition),
		generic.NewResource(tagDefinition),
		generic.NewResource(domainDefinition),
		generic.NewResource(bootDefinition),
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		generic.NewDataSource(hostDefinition),
		generic.NewDataSource(tagDefinition),
		generic.NewDataSource(domainDefinition),
		generic.NewDataSource(bootDefinition),
		generic.NewDataSource(rangeDefinition),
		generic.NewDataSource(optionDefinition),
		generic.NewDataSource(settingsDefinition),
	}
}
