package generic

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// Terraform sends write-only values only in config; Create and Update must
// still see them in the model they convert to the API struct.
func TestPlanWithWriteOnly(t *testing.T) {
	ctx := context.Background()
	s := schema.Schema{Attributes: map[string]schema.Attribute{
		"name":        schema.StringAttribute{Optional: true},
		"password_wo": schema.StringAttribute{Optional: true, Sensitive: true, WriteOnly: true},
	}}
	typ := s.Type().TerraformType(ctx)
	obj := func(name, pw tftypes.Value) tftypes.Value {
		return tftypes.NewValue(typ, map[string]tftypes.Value{"name": name, "password_wo": pw})
	}
	null := tftypes.NewValue(tftypes.String, nil)
	plan := tfsdk.Plan{Schema: s, Raw: obj(tftypes.NewValue(tftypes.String, "planned"), null)}
	config := tfsdk.Config{Schema: s, Raw: obj(tftypes.NewValue(tftypes.String, "configured"), tftypes.NewValue(tftypes.String, "secret"))}

	got, diags := planWithWriteOnly(ctx, s, plan, config)
	if diags.HasError() {
		t.Fatal(diags)
	}
	var m struct {
		Name       types.String `tfsdk:"name"`
		PasswordWO types.String `tfsdk:"password_wo"`
	}
	if diags := got.Get(ctx, &m); diags.HasError() {
		t.Fatal(diags)
	}
	if m.PasswordWO.ValueString() != "secret" {
		t.Errorf("password_wo = %s, want the config value", m.PasswordWO)
	}
	if m.Name.ValueString() != "planned" {
		t.Errorf("name = %s, want the planned value, not config", m.Name)
	}
	if !plan.Raw.Equal(obj(tftypes.NewValue(tftypes.String, "planned"), null)) {
		t.Error("the request plan was modified")
	}
}
