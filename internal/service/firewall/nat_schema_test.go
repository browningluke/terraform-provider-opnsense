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
	in := &firewall.NAT{
		Enabled: "1", Sequence: "1", Interface: "opt10", IPProtocol: "inet", Protocol: "any",
		SourceNet: "LAN_Interfaces", DestinationNet: "any", Description: "NAT out via LTE",
		NoSync: "1", Categories: api.SelectedMapList{"b-uuid", "a-uuid"}, PoolOptions: "source-hash",
		PoolOptionsSourceHashKey: "0x0123456789abcdef0123456789abcdef",
		EndpointIndependent:      "1", SetLocalTag: "lte", MatchLocalTag: "lan",
	}
	model, err := convertNATStructToSchema(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !model.NoSync.ValueBool() || len(model.Categories.Elements()) != 2 || model.PoolOptions.ValueString() != "source-hash" ||
		!model.EndpointIndependent.ValueBool() || model.SetLocalTag.ValueString() != "lte" {
		t.Fatalf("unexpected model: %+v", model)
	}
	out, err := convertNATSchemaToStruct(model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.NoSync != "1" || out.PoolOptions != "source-hash" || out.PoolOptionsSourceHashKey != in.PoolOptionsSourceHashKey ||
		out.EndpointIndependent != "1" || out.SetLocalTag != "lte" || out.MatchLocalTag != "lan" ||
		len(out.Categories) != 2 || out.Categories[0] != "a-uuid" {
		t.Fatalf("round trip mismatch: %+v", out)
	}
}
