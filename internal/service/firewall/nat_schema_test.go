package firewall

import (
	"context"
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/firewall"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestNatDescriptionValidator(t *testing.T) {
	tests := map[string]bool{
		"WG_ProtonDE NAT":               true,
		"Redirect ZT to ZT_DEBIAN":      true,
		"tardis: audit (infra repo) #1": true,
		"Disable ZT NAT":                true,
		"first line\nsecond line":       false,
		"carriage\rreturn":              false,
		"nul\x00byte":                   false,
		"form\ffeed":                    false,
	}

	for description, valid := range tests {
		request := validator.StringRequest{
			Path:        path.Root("description"),
			ConfigValue: types.StringValue(description),
		}
		response := &validator.StringResponse{}
		natDescriptionValidator.ValidateString(context.Background(), request, response)

		if response.Diagnostics.HasError() == valid {
			t.Errorf("description %q: valid = %t, got errors: %v", description, valid, response.Diagnostics)
		}
	}
}

func TestConvertNATPoolAndTagFields(t *testing.T) {
	str := func(v string) *string { return &v }
	pool, cats := api.SelectedMap("source-hash"), api.SelectedMapList{"b-uuid", "a-uuid"}
	in := &firewall.NAT{
		Enabled: "1", Sequence: "1", Interface: "opt10", IPProtocol: "inet", Protocol: "any",
		SourceNet: "LAN_Interfaces", DestinationNet: "any", Description: "NAT out via LTE",
		NoSync: "1", Categories: &cats, PoolOptions: &pool,
		PoolOptionsSourceHashKey: str("0x0123456789abcdef0123456789abcdef"),
		EndpointIndependent:      "1", SetLocalTag: str("lte"), MatchLocalTag: str("lan"),
	}
	model, err := convertNATStructToSchema(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out, err := convertNATSchemaToStruct(model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.NoSync != "1" || *out.PoolOptions != "source-hash" || *out.PoolOptionsSourceHashKey != *in.PoolOptionsSourceHashKey ||
		out.EndpointIndependent != "1" || *out.SetLocalTag != "lte" || *out.MatchLocalTag != "lan" || len(*out.Categories) != 2 {
		t.Fatalf("round trip mismatch: %+v", out)
	}

	// Older OPNsense versions don't return the 26.7 fields: they read as empty, and an empty
	// value is still sent (as "", which those versions ignore) rather than left out.
	in.PoolOptions, in.PoolOptionsSourceHashKey, in.Categories = nil, nil, nil
	model, _ = convertNATStructToSchema(in)
	if model.PoolOptions.ValueString() != "" || model.PoolOptionsSourceHashKey.ValueString() != "" || len(model.Categories.Elements()) != 0 {
		t.Fatalf("unexpected model for missing fields: %+v", model)
	}
	out, _ = convertNATSchemaToStruct(model)
	if out.PoolOptions == nil || *out.PoolOptions != "" || out.Categories == nil || len(*out.Categories) != 0 {
		t.Fatalf("empty values must still be sent to clear them: %+v", out)
	}
}
