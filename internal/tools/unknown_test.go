package tools

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestResolveUnknown(t *testing.T) {
	type model struct {
		A types.String
		B types.Bool
		c int
	}
	plan := &model{A: types.StringValue("set"), B: types.BoolUnknown()}
	if !HasUnknown(plan) {
		t.Fatal("HasUnknown: want true")
	}
	ResolveUnknown(plan, &model{A: types.StringValue("remote"), B: types.BoolValue(true)})
	if plan.A.ValueString() != "set" || !plan.B.ValueBool() {
		t.Fatalf("ResolveUnknown: got %v", plan)
	}
	if HasUnknown(plan) {
		t.Fatal("HasUnknown after resolve: want false")
	}
}
