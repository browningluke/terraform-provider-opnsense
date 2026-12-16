package kea

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

func testSubnetModel() *dhcpv4SubnetModel {
	empty := tools.EmptySetValue(types.StringType)
	return &dhcpv4SubnetModel{
		Subnet:            types.StringValue("192.0.2.0/24"),
		Pools:             empty,
		MatchClientId:     types.BoolValue(true),
		AutoCollect:       types.BoolValue(true),
		Routers:           empty,
		StaticRoutes:      tools.EmptySetValue(types.ObjectType{AttrTypes: keaStaticRouteTypes}),
		DomainNameServers: empty,
		DomainName:        types.StringValue(""),
		DomainSearch:      empty,
		NTPServers:        empty,
		TimeServers:       empty,
		NextServer:        types.StringValue(""),
		TFTPServer:        types.StringValue(""),
		TFTPBootfile:      types.StringValue(""),
		Description:       types.StringValue(""),
	}
}

func TestCopySubnetV4Unmodelled(t *testing.T) {
	src := &kea.SubnetV4{DdnsForwardZone: "lan.example.com", DdnsDomainKeySecret: "c2VjcmV0", DdnsDnsPort: "53530",
		Option: api.SelectedMapList{"option-uuid"}, Allocator: "random", PingCheck: "1"}
	dst := &kea.SubnetV4{Subnet: "192.0.2.0/24"}
	copySubnetV4Unmodelled(dst, src)
	if dst.Subnet != "192.0.2.0/24" || dst.DdnsForwardZone != "lan.example.com" ||
		dst.DdnsDomainKeySecret != "c2VjcmV0" || dst.DdnsDnsPort != "53530" ||
		len(dst.Option) != 1 || dst.Option[0] != "option-uuid" || dst.Allocator != "random" || dst.PingCheck != "1" {
		t.Fatalf("unexpected result: %+v", dst)
	}
}

func TestConvertDhcpv4SubnetOptions(t *testing.T) {
	model, err := convertDhcpv4SubnetStructToSchema(&kea.SubnetV4{Subnet: "192.0.2.0/24", Option: api.SelectedMapList{"a", "b"}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(model.Options.Elements()) != 2 {
		t.Fatalf("expected 2 options, got %v", model.Options)
	}
	out, err := convertDhcpv4SubnetSchemaToStruct(model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out.Option) != 2 {
		t.Fatalf("expected 2 options in struct, got %v", out.Option)
	}
	empty, _ := convertDhcpv4SubnetStructToSchema(&kea.SubnetV4{Subnet: "192.0.2.0/24", Option: api.SelectedMapList{""}})
	if empty.Options.IsNull() || len(empty.Options.Elements()) != 0 {
		t.Fatalf("expected an empty options set, got %v", empty.Options)
	}
}

func TestConvertDhcpv4SubnetAllocatorPingCheck(t *testing.T) {
	model, _ := convertDhcpv4SubnetStructToSchema(&kea.SubnetV4{Subnet: "192.0.2.0/24", Allocator: "flq", PingCheck: "1"})
	if model.Allocator.ValueString() != "flq" || !model.PingCheck.ValueBool() {
		t.Fatalf("unexpected model: allocator %v ping_check %v", model.Allocator, model.PingCheck)
	}
	out, _ := convertDhcpv4SubnetSchemaToStruct(model)
	if out.Allocator != "flq" || out.PingCheck != "1" {
		t.Fatalf("unexpected struct: %+v", out)
	}
	def, _ := convertDhcpv4SubnetStructToSchema(&kea.SubnetV4{Subnet: "192.0.2.0/24"})
	if def.Allocator.ValueString() != "" || def.PingCheck.ValueBool() {
		t.Fatalf("unexpected defaults: allocator %v ping_check %v", def.Allocator, def.PingCheck)
	}
}

func TestDhcpv4SubnetValidLifetimeSchemaToStruct(t *testing.T) {
	model, err := convertDhcpv4SubnetStructToSchema(&kea.SubnetV4{})
	require.NoError(t, err)
	model.ValidLifetime = types.Int64Value(86400)

	result, err := convertDhcpv4SubnetSchemaToStruct(model)
	require.NoError(t, err)
	require.Equal(t, "86400", result.ValidLifetime)
}

func TestDhcpv4SubnetValidLifetimeSchemaToStructUnset(t *testing.T) {
	model, err := convertDhcpv4SubnetStructToSchema(&kea.SubnetV4{})
	require.NoError(t, err)

	result, err := convertDhcpv4SubnetSchemaToStruct(model)
	require.NoError(t, err)
	require.Empty(t, result.ValidLifetime)
}

func TestDhcpv4SubnetValidLifetimeStructToSchema(t *testing.T) {
	model, err := convertDhcpv4SubnetStructToSchema(&kea.SubnetV4{ValidLifetime: "86400"})
	require.NoError(t, err)
	require.Equal(t, int64(86400), model.ValidLifetime.ValueInt64())

	model, err = convertDhcpv4SubnetStructToSchema(&kea.SubnetV4{})
	require.NoError(t, err)
	require.True(t, model.ValidLifetime.IsNull())
}
