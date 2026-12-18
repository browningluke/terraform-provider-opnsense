package interfaces

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/interfaces"
)

func TestConvertGlobalSettingsRoundTrip(t *testing.T) {
	// Shape of /api/interfaces/settings/get on the router.
	in := &interfaces.GlobalSettings{
		DisableChecksumOffloading:     "1",
		DisableSegmentationOffloading: "1",
		DisableLargeReceiveOffloading: "1",
		DisableVlanHwFilter:           "1",
		DisableIpv6:                   "0",
		Dhcp6NoRelease:                "0",
		Dhcp6Debug:                    "0",
		Dhcp6Duid:                     "",
		Dhcp6RaTimeout:                "10",
	}
	model := convertGlobalSettingsStructToSchema(in)
	if model.Id.ValueString() != globalSettingsID || !model.Dhcp6Duid.IsNull() ||
		model.DisableVlanHwFilter.ValueString() != "1" || model.Dhcp6RaTimeout.ValueInt64() != 10 {
		t.Errorf("unexpected model: %+v", model)
	}
	if out := convertGlobalSettingsSchemaToStruct(model); *out != *in {
		t.Errorf("round trip mismatch: got %+v, want %+v", out, in)
	}
}

func TestConvertGlobalSettingsEmptyRequired(t *testing.T) {
	model := convertGlobalSettingsStructToSchema(&interfaces.GlobalSettings{})
	if model.DisableVlanHwFilter.ValueString() != "2" || model.Dhcp6RaTimeout.ValueInt64() != 10 {
		t.Errorf("expected model defaults, got %q %v", model.DisableVlanHwFilter.ValueString(), model.Dhcp6RaTimeout)
	}
}
