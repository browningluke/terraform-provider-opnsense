package firewall

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/firewall"
)

func TestConvertSourceNatSettings(t *testing.T) {
	model := convertSourceNatSettingsStructToSchema(&firewall.SourceNatFilter{General: firewall.SourceNatGeneral{SnatMode: "hybrid"}})
	if model.Mode.ValueString() != "hybrid" || model.Id.ValueString() != sourceNatSettingsID {
		t.Fatalf("unexpected model: %+v", model)
	}
	if out := convertSourceNatSettingsSchemaToStruct(model); out.General.SnatMode != "hybrid" {
		t.Fatalf("unexpected struct: %+v", out)
	}
	if def := convertSourceNatSettingsStructToSchema(&firewall.SourceNatFilter{}); def.Mode.ValueString() != "automatic" {
		t.Fatalf("expected automatic default, got %q", def.Mode.ValueString())
	}
}
