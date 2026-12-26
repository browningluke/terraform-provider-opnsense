package unbound

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/unbound"
	"github.com/hashicorp/terraform-plugin-framework/types"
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

	// Unset (unknown) values are sent empty, so the client omits them.
	model.General.EnableStatistics = types.BoolUnknown()
	model.Advanced.BelowNxDomain = types.BoolUnknown()
	out, err = convertSettingsSchemaToStruct(model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.General.Stats != "" || out.Advanced.BelowNxDomain != "" {
		t.Errorf("unset values sent: stats %q belownxdomain %q", out.General.Stats, out.Advanced.BelowNxDomain)
	}
}
