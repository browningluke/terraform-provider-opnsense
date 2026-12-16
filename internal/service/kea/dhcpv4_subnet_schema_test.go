package kea

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

func ddnsTestSubnetModel() *dhcpv4SubnetModel {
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

		subnetDdnsModel: subnetDdnsModel{
			DdnsForwardZone:            types.StringValue("lan.example.com"),
			DdnsReverseZone:            types.StringValue("2.0.192.in-addr.arpa"),
			DdnsQualifyingSuffix:       types.StringValue("lan.example.com"),
			DdnsDnsServer:              types.StringValue("127.0.0.1"),
			DdnsDnsPort:                types.Int64Value(53530),
			DdnsDomainKeyName:          types.StringValue("rndc-key"),
			DdnsDomainKeyAlgorithm:     types.StringValue("hmac-sha512"),
			DdnsOverrideNoUpdate:       types.BoolValue(true),
			DdnsOverrideClientUpdate:   types.BoolValue(true),
			DdnsUpdateOnRenew:          types.BoolValue(false),
			DdnsConflictResolutionMode: types.StringValue("no-check-with-dhcid"),
		},
	}
}

func TestConvertDhcpv4SubnetSchemaToStructDdns(t *testing.T) {
	got, err := convertDhcpv4SubnetSchemaToStruct(ddnsTestSubnetModel())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := map[string][2]string{
		"ddns_forward_zone":             {got.DdnsForwardZone, "lan.example.com"},
		"ddns_reverse_zone":             {got.DdnsReverseZone, "2.0.192.in-addr.arpa"},
		"ddns_qualifying_suffix":        {got.DdnsQualifyingSuffix, "lan.example.com"},
		"ddns_dns_server":               {got.DdnsDnsServer, "127.0.0.1"},
		"ddns_dns_port":                 {got.DdnsDnsPort, "53530"},
		"ddns_domain_key_name":          {got.DdnsDomainKeyName, "rndc-key"},
		"ddns_domain_key_algorithm":     {string(got.DdnsDomainKeyAlgorithm), "hmac-sha512"},
		"ddns_override_no_update":       {got.DdnsOverrideNoUpdate, "1"},
		"ddns_override_client_update":   {got.DdnsOverrideClientUpdate, "1"},
		"ddns_update_on_renew":          {got.DdnsUpdateOnRenew, "0"},
		"ddns_conflict_resolution_mode": {string(got.DdnsConflictResolutionMode), "no-check-with-dhcid"},
	}
	for field, v := range want {
		if v[0] != v[1] {
			t.Errorf("%s: got %q, want %q", field, v[0], v[1])
		}
	}
}

func TestConvertDhcpv4SubnetDdnsPortSentinel(t *testing.T) {
	m := ddnsTestSubnetModel()
	m.DdnsDnsPort = types.Int64Value(-1)
	got, err := convertDhcpv4SubnetSchemaToStruct(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.DdnsDnsPort != "" {
		t.Fatalf("expected -1 to map to empty port, got %q", got.DdnsDnsPort)
	}

	model, err := convertDhcpv4SubnetStructToSchema(&kea.SubnetV4{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if model.DdnsDnsPort.ValueInt64() != -1 {
		t.Fatalf("expected empty port to map to -1, got %d", model.DdnsDnsPort.ValueInt64())
	}
	if model.DdnsDomainKeyAlgorithm.ValueString() != "" || model.DdnsConflictResolutionMode.ValueString() != "" {
		t.Fatalf("expected empty selections, got %q / %q",
			model.DdnsDomainKeyAlgorithm.ValueString(), model.DdnsConflictResolutionMode.ValueString())
	}
}

func TestConvertDhcpv4SubnetStructToSchemaDdns(t *testing.T) {
	model, err := convertDhcpv4SubnetStructToSchema(&kea.SubnetV4{
		DdnsForwardZone:            "lan.example.com",
		DdnsDnsServer:              "127.0.0.1",
		DdnsDnsPort:                "53530",
		DdnsDomainKeySecret:        "c2VjcmV0",
		DdnsDomainKeyAlgorithm:     api.SelectedMap("hmac-sha256"),
		DdnsOverrideClientUpdate:   "1",
		DdnsConflictResolutionMode: api.SelectedMap("check-exists-with-dhcid"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if model.DdnsForwardZone.ValueString() != "lan.example.com" ||
		model.DdnsDnsServer.ValueString() != "127.0.0.1" ||
		model.DdnsDnsPort.ValueInt64() != 53530 ||
		model.DdnsDomainKeyAlgorithm.ValueString() != "hmac-sha256" ||
		!model.DdnsOverrideClientUpdate.ValueBool() ||
		model.DdnsOverrideNoUpdate.ValueBool() ||
		model.DdnsConflictResolutionMode.ValueString() != "check-exists-with-dhcid" {
		t.Fatalf("unexpected model: %+v", model)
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
