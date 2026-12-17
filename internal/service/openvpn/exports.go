package openvpn

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewResource(instanceDefinition),
		generic.NewResource(staticKeyDefinition),
		generic.NewResource(clientOverwriteDefinition),
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		generic.NewDataSource(instanceDefinition),
		generic.NewDataSource(staticKeyDefinition),
		generic.NewDataSource(clientOverwriteDefinition),
	}
}

func EphemeralResources(ctx context.Context) []func() ephemeral.EphemeralResource {
	return []func() ephemeral.EphemeralResource{
		newGenerateKeyEphemeral,
	}
}
