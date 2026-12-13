package hostdiscovery

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/hostdiscovery"
)

// Shape of the router's settings (defaults).
func TestConvertHostdiscoverySettings(t *testing.T) {
	in := &hostdiscovery.Settings{General: hostdiscovery.General{
		Enabled: "1", Promiscuous: "0", Verbose: "0", SkipNets: api.SelectedMapList{""}, Interface: api.SelectedMapList{},
	}}
	model := convertServiceSettingsStructToSchema(in)
	if len(model.SkipNetworks.Elements()) != 0 || model.Expire4Interval.ValueInt64() != -1 || !model.Enabled.ValueBool() {
		t.Fatalf("unexpected model: %+v", model)
	}
	out := convertServiceSettingsSchemaToStruct(model)
	if out.General.Enabled != "1" || out.General.Expire4Interval != "" || len(out.General.SkipNets) != 0 {
		t.Fatalf("unexpected struct: %+v", out)
	}
}
