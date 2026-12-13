package nodeexporter

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/nodeexporter"
)

func TestConvertNodeExporterSettings(t *testing.T) {
	// Collectors without a stored value read back as "" (the model has no defaults).
	in := &nodeexporter.General{
		Enabled: "1", ListenAddress: "192.0.2.1", ListenPort: "9100",
		Cpu: "1", Netdev: "1", Zfs: "", Ntp: "0",
	}
	model := convertServiceSettingsStructToSchema(in)
	if !model.Enabled.ValueBool() || model.ListenAddress.ValueString() != "192.0.2.1" ||
		model.ListenPort.ValueInt64() != 9100 || !model.CollectorCpu.ValueBool() ||
		!model.CollectorNetdev.ValueBool() || model.CollectorZfs.ValueBool() || model.CollectorNtp.ValueBool() {
		t.Fatalf("unexpected model: %+v", model)
	}
	out := convertServiceSettingsSchemaToStruct(model)
	if out.Enabled != "1" || out.ListenAddress != "192.0.2.1" || out.ListenPort != "9100" ||
		out.Cpu != "1" || out.Netdev != "1" || out.Zfs != "0" || out.Ntp != "0" || out.Interrupts != "" {
		t.Fatalf("unexpected struct: %+v", out)
	}
}
