package kea

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/kea"
)

// Shape of a tracked-prefix subnet on the router: no subnet, dynamic prefix
// and option data autocollect enabled.
func TestConvertDhcpv6SubnetDynamicPrefix(t *testing.T) {
	in := &kea.SubnetV6{Interface: "opt3", DynamicPrefix: "1", OptionDataAutoCollect: "1"}
	model, err := convertDhcpv6SubnetStructToSchema(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if model.Subnet.ValueString() != "" || !model.DynamicPrefix.ValueBool() || !model.AutoCollect.ValueBool() ||
		model.Interface.ValueString() != "opt3" || len(model.Pools.Elements()) != 0 {
		t.Fatalf("unexpected model: %+v", model)
	}
	out, err := convertDhcpv6SubnetSchemaToStruct(model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Subnet != "" || out.DynamicPrefix != "1" || out.OptionDataAutoCollect != "1" || out.Pools != "" {
		t.Fatalf("round trip mismatch: %+v", out)
	}
}
