package kea

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/kea"
)

func TestConvertDhcpv6SubnetNewFields(t *testing.T) {
	in := &kea.SubnetV6{
		Interface: "opt3", DynamicPrefix: "1", OptionDataAutoCollect: "1",
		SubnetId: "1", ValidLifetime: "3600", Option: api.SelectedMapList{"opt-uuid"},
		DdnsForwardZone: "v6.example.com.", DdnsDnsServer: "127.0.0.1", DdnsDnsPort: "53530",
		DdnsDomainKeyName: "rndc-key", DdnsDomainKeySecret: "c2VjcmV0", DdnsDomainKeyAlgorithm: "hmac-sha512",
		DdnsUpdateOnRenew: "1",
		OptionData:        kea.OptionDataV6{V6Dnr: "100,resolver.example.com"},
	}
	model, err := convertDhcpv6SubnetStructToSchema(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if model.SubnetId.ValueInt64() != 1 || model.ValidLifetime.ValueInt64() != 3600 || len(model.Options.Elements()) != 1 ||
		model.DdnsForwardZone.ValueString() != "v6.example.com." || model.DdnsDnsPort.ValueInt64() != 53530 ||
		!model.DdnsUpdateOnRenew.ValueBool() || model.V6Dnr.ValueString() != in.OptionData.V6Dnr {
		t.Fatalf("unexpected model: %+v", model)
	}
	out, err := convertDhcpv6SubnetSchemaToStruct(model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.SubnetId != "1" || out.ValidLifetime != "3600" || len(out.Option) != 1 || out.DdnsForwardZone != in.DdnsForwardZone ||
		out.DdnsDomainKeyAlgorithm != "hmac-sha512" || out.OptionData.V6Dnr != in.OptionData.V6Dnr {
		t.Fatalf("round trip mismatch: %+v", out)
	}
	if out.DdnsDomainKeySecret != "" {
		t.Fatalf("the secret must only be set by the resource")
	}
}
