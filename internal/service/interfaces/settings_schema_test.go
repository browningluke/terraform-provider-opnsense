package interfaces

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/browningluke/opnsense-go/pkg/interfaces"
)

func TestConvertSettingsRoundTrip(t *testing.T) {
	// Shape of /api/interfaces/settings/get on a default install.
	in := &interfaces.GlobalSettings{
		DisableChecksumOffloading:     "1",
		DisableSegmentationOffloading: "1",
		DisableLargeReceiveOffloading: "1",
		DisableVlanHwFilter:           "2",
		DisableIpv6:                   "0",
		Dhcp6NoRelease:                "0",
		Dhcp6Debug:                    "0",
		Dhcp6Duid:                     "",
		Dhcp6RaTimeout:                "10",
	}
	model, _ := convertSettingsStructToSchema(in)
	if model.VlanHwFilter.ValueString() != "default" || model.Dhcp6Duid.ValueString() != "" || model.Dhcp6RaTimeout.ValueInt64() != 10 {
		t.Errorf("unexpected model: %+v", model)
	}
	for name, key := range vlanHwFilterValues {
		model.VlanHwFilter = types.StringValue(name)
		if out, _ := convertSettingsSchemaToStruct(model); string(out.DisableVlanHwFilter) != key {
			t.Errorf("vlan_hw_filter %q sent as %q, want %q", name, out.DisableVlanHwFilter, key)
		}
	}
	model.VlanHwFilter = types.StringValue("default")
	if out, _ := convertSettingsSchemaToStruct(model); *out != *in {
		t.Errorf("round trip mismatch: got %+v, want %+v", out, in)
	}
}
