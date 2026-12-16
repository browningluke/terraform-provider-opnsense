package kea

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/kea"
)

func TestConvertDhcpv6OptionRoundTrip(t *testing.T) {
	in := &kea.OptionV6{Code: "23", Encoding: "ipv6-address", Data: "2001:db8::53", Force: "1", Description: "DNS"}
	model, err := convertDhcpv6OptionStructToSchema(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if model.Code.ValueInt64() != 23 || model.MatchCode.ValueInt64() != -1 || !model.MatchData.IsNull() {
		t.Fatalf("unexpected model: %+v", model)
	}
	out, err := convertDhcpv6OptionSchemaToStruct(model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Code != "23" || out.Encoding != "ipv6-address" || out.Data != in.Data || out.Force != "1" || out.MatchCode != "" {
		t.Fatalf("round trip mismatch: %+v", out)
	}
}
