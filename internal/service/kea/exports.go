package kea

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		// Deprecated: use dhcpv4 variants
		newPeerResource,
		newReservationResource,
		newSubnetResource,
		// DHCPv4
		newDhcpv4PeerResource,
		generic.NewResource(dhcpv4ReservationDefinition),
		generic.NewResource(dhcpv4SubnetDefinition),
		generic.NewResource(dhcpv4OptionDefinition),
		// DHCPv6
		newDhcpv6PeerResource,
		generic.NewResource(dhcpv6ReservationDefinition),
		generic.NewResource(dhcpv6SubnetDefinition),
		generic.NewResource(dhcpv6OptionDefinition),
		newDhcpv6PdPoolResource,
		generic.NewSingletonResource(dhcpv4SettingsDefinition),
		generic.NewSingletonResource(dhcpv6SettingsDefinition),
		generic.NewSingletonResource(ddnsSettingsDefinition),
		// Control agent
		newCtrlAgentResource,
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		// Deprecated: use dhcpv4 variants
		newPeerDataSource,
		newReservationDataSource,
		newSubnetDataSource,
		// DHCPv4
		newDhcpv4PeerDataSource,
		generic.NewDataSource(dhcpv4ReservationDefinition),
		generic.NewDataSource(dhcpv4SubnetDefinition),
		generic.NewDataSource(dhcpv4OptionDefinition),
		// DHCPv6
		newDhcpv6PeerDataSource,
		generic.NewDataSource(dhcpv6ReservationDefinition),
		generic.NewDataSource(dhcpv6SubnetDefinition),
		generic.NewDataSource(dhcpv6OptionDefinition),
		newDhcpv6PdPoolDataSource,
		generic.NewDataSource(dhcpv4SettingsDefinition),
		generic.NewDataSource(dhcpv6SettingsDefinition),
		generic.NewDataSource(ddnsSettingsDefinition),
		// Control agent
		newCtrlAgentDataSource,
	}
}
