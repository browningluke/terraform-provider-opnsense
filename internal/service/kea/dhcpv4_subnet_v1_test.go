package kea

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/kea"
)

func TestConvertDhcpv4SubnetNewFields(t *testing.T) {
	in := &kea.SubnetV4{
		Subnet: "192.0.2.0/24", Interface: "lan", MatchCode: "60", MatchEncoding: "string", MatchData: "ubnt",
		SubnetId: "7", ValidLifetime: "7200",
		OptionData: kea.OptionDataV4{
			ClasslessStaticRoute: "10.10.0.0/16 - 192.0.2.1,10.20.0.0/16 - 192.0.2.2",
			V6OnlyPreferred:      "300",
			V4Dnr:                "100,resolver.example.com",
		},
	}
	model, err := convertDhcpv4SubnetStructToSchema(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if model.Interface.ValueString() != "lan" || model.MatchCode.ValueInt64() != 60 || model.SubnetId.ValueInt64() != 7 ||
		model.ValidLifetime.ValueInt64() != 7200 || model.V6OnlyPreferred.ValueInt64() != 300 ||
		len(model.ClasslessStaticRoutes.Elements()) != 2 {
		t.Fatalf("unexpected model: %+v", model)
	}
	out, err := convertDhcpv4SubnetSchemaToStruct(model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Interface != "lan" || out.MatchCode != "60" || out.MatchEncoding != "string" || out.MatchData != "ubnt" ||
		out.SubnetId != "7" || out.ValidLifetime != "7200" || out.OptionData.V6OnlyPreferred != "300" ||
		out.OptionData.V4Dnr != in.OptionData.V4Dnr || len(out.OptionData.ClasslessStaticRoute) != len(in.OptionData.ClasslessStaticRoute) {
		t.Fatalf("round trip mismatch: %+v", out)
	}

	// Empty values map to the sentinels and an unset subnet_id stays empty.
	empty, _ := convertDhcpv4SubnetStructToSchema(&kea.SubnetV4{Subnet: "192.0.2.0/24"})
	if empty.MatchCode.ValueInt64() != -1 || !empty.ValidLifetime.IsNull() || !empty.SubnetId.IsNull() ||
		len(empty.ClasslessStaticRoutes.Elements()) != 0 {
		t.Fatalf("unexpected empty model: %+v", empty)
	}
	if got, _ := convertDhcpv4SubnetSchemaToStruct(empty); got.SubnetId != "" || got.MatchCode != "" || got.ValidLifetime != "" {
		t.Fatalf("unexpected empty struct: %+v", got)
	}
}

func TestKeepSubnetV4Identity(t *testing.T) {
	dst := &kea.SubnetV4{}
	keepSubnetV4Identity(dst, &kea.SubnetV4{SubnetId: "3"})
	if dst.SubnetId != "3" {
		t.Fatalf("expected the current subnet_id to be kept, got %q", dst.SubnetId)
	}
}

func TestKeepSubnetV4Ddns(t *testing.T) {
	current := &kea.SubnetV4{DdnsForwardZone: "lan.example.com", DdnsDomainKeySecret: "c2VjcmV0", DdnsDnsPort: "53530"}
	dst := &kea.SubnetV4{Subnet: "192.0.2.0/24"}
	keepSubnetV4Ddns(dst, current)
	if dst.Subnet != "192.0.2.0/24" || dst.DdnsForwardZone != "lan.example.com" ||
		dst.DdnsDomainKeySecret != "c2VjcmV0" || dst.DdnsDnsPort != "53530" {
		t.Fatalf("unexpected subnet: %+v", dst)
	}
}
