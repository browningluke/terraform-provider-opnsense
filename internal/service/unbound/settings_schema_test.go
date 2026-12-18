package unbound

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/unbound"
)

func TestConvertSettingsStatsBelowNxDomain(t *testing.T) {
	in := &unbound.SettingsMonad{}
	in.Unbound.General.Stats = "1"
	in.Unbound.Advanced.BelowNxDomain = "0"
	model, err := convertSettingsStructToSchema(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !model.General.EnableStatistics.ValueBool() || model.Advanced.BelowNxDomain.ValueBool() {
		t.Errorf("unexpected model: stats %v below_nxdomain %v", model.General.EnableStatistics, model.Advanced.BelowNxDomain)
	}
	out, err := convertSettingsSchemaToStruct(model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.General.Stats != "1" || out.Advanced.BelowNxDomain != "0" {
		t.Errorf("round trip mismatch: stats %q belownxdomain %q", out.General.Stats, out.Advanced.BelowNxDomain)
	}

	// Empty belownxdomain falls back to the model default (true).
	def, _ := convertSettingsStructToSchema(&unbound.SettingsMonad{})
	if !def.Advanced.BelowNxDomain.ValueBool() {
		t.Errorf("expected below_nxdomain default true")
	}
}
