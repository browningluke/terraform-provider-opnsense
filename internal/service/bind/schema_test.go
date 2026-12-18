package bind

import (
	"context"
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/bind"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestConvertDomainRoundTrip(t *testing.T) {
	in := &bind.PrimaryDomain{
		DomainName:           "example.com",
		Enabled:              "1",
		AllowQuery:           api.SelectedMapList{"acl-uuid"},
		AllowTransfer:        api.SelectedMapList{},
		AllowRndcUpdate:      "1",
		AllowNotifySecondary: api.SelectedMapList{"192.0.2.1"},
		TimeToLive:           "3600",
		Refresh:              "21600",
		Retry:                "3600",
		Expire:               "3542400",
		Negative:             "3600",
		MailAdmin:            "hostmaster.example.com",
		DnsServer:            "ns.example.com",
	}
	model, err := convertDomainStructToSchema(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out, err := convertDomainSchemaToStruct(model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Type != domainTypePrimary {
		t.Errorf("expected type %q, got %q", domainTypePrimary, out.Type)
	}
	if out.DomainName != in.DomainName || out.TimeToLive != in.TimeToLive ||
		out.AllowRndcUpdate != "1" || out.AllowRndcTransfer != "0" ||
		len(out.AllowQuery) != 1 || out.AllowQuery[0] != "acl-uuid" ||
		len(out.AllowNotifySecondary) != 1 || out.MailAdmin != in.MailAdmin || out.DnsServer != in.DnsServer {
		t.Errorf("round trip mismatch: %+v", out)
	}
}

func TestConvertRecordRoundTrip(t *testing.T) {
	in := &bind.Record{Domain: "dom-uuid", Enabled: "1", Name: "www", Type: "AAAA", Value: "2001:db8::1"}
	model, err := convertRecordStructToSchema(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out, err := convertRecordSchemaToStruct(model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if *out != *in {
		t.Errorf("round trip mismatch: got %+v, want %+v", out, in)
	}
}

func TestConvertAclRoundTrip(t *testing.T) {
	in := &bind.Acl{Enabled: "0", Name: "lan", Networks: api.SelectedMapList{"10.0.0.0/8", "192.168.0.0/16"}}
	model, err := convertAclStructToSchema(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out, err := convertAclSchemaToStruct(model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Enabled != "0" || out.Name != "lan" || len(out.Networks) != 2 {
		t.Errorf("round trip mismatch: %+v", out)
	}
}

// TestDomainDataSourceModelMatchesSchema makes sure the embedded data source
// model can be written to state with the data source schema.
func TestDomainDataSourceModelMatchesSchema(t *testing.T) {
	ctx := context.Background()
	s := domainDataSourceSchema()
	model, _ := convertDomainStructToSchema(&bind.PrimaryDomain{DomainName: "example.com"})
	model.Id = types.StringValue("uuid")
	ds := domainDataSourceModel{domainResourceModel: *model, Type: types.StringValue("primary"), Serial: types.StringValue("1")}

	state := tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}
	if diags := state.Set(ctx, &ds); diags.HasError() {
		t.Fatalf("state.Set failed: %v", diags)
	}
}

func TestResourceModelsMatchSchemas(t *testing.T) {
	ctx := context.Background()
	acl, _ := convertAclStructToSchema(&bind.Acl{Name: "a", Networks: api.SelectedMapList{"10.0.0.0/8"}})
	acl.Id = types.StringValue("uuid")
	dom, _ := convertDomainStructToSchema(&bind.PrimaryDomain{DomainName: "example.com"})
	dom.Id = types.StringValue("uuid")
	rec, _ := convertRecordStructToSchema(&bind.Record{Domain: "d", Type: "A", Value: "192.0.2.1"})
	rec.Id = types.StringValue("uuid")

	for name, c := range map[string]struct {
		s tfsdk.State
		v any
	}{
		"acl":    {v: acl, s: tfsdk.State{Schema: aclResourceSchema()}},
		"domain": {v: dom, s: tfsdk.State{Schema: domainResourceSchema()}},
		"record": {v: rec, s: tfsdk.State{Schema: recordResourceSchema()}},
	} {
		c.s.Raw = tftypes.NewValue(c.s.Schema.Type().TerraformType(ctx), nil)
		if diags := c.s.Set(ctx, c.v); diags.HasError() {
			t.Errorf("%s: state.Set failed: %v", name, diags)
		}
	}
}
