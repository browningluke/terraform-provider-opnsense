package validators

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestRequiredWhenStringEqualsOneOf(t *testing.T) {
	s := schema.Schema{Attributes: map[string]schema.Attribute{
		"type":        schema.StringAttribute{Optional: true},
		"use_backend": schema.StringAttribute{Optional: true},
	}}
	objType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"type":        tftypes.String,
		"use_backend": tftypes.String,
	}}
	v := RequiredWhenStringEqualsOneOf(path.MatchRoot("use_backend"), path.MatchRoot("type"), []string{"use_backend"})

	cases := map[string]struct {
		typ, dependent tftypes.Value
		wantErr        bool
	}{
		"triggered, set":     {tftypes.NewValue(tftypes.String, "use_backend"), tftypes.NewValue(tftypes.String, "uuid"), false},
		"triggered, unknown": {tftypes.NewValue(tftypes.String, "use_backend"), tftypes.NewValue(tftypes.String, tftypes.UnknownValue), false},
		"triggered, null":    {tftypes.NewValue(tftypes.String, "use_backend"), tftypes.NewValue(tftypes.String, nil), true},
		"triggered, empty":   {tftypes.NewValue(tftypes.String, "use_backend"), tftypes.NewValue(tftypes.String, ""), true},
		"not triggered":      {tftypes.NewValue(tftypes.String, "http-request"), tftypes.NewValue(tftypes.String, nil), false},
		"condition unknown":  {tftypes.NewValue(tftypes.String, tftypes.UnknownValue), tftypes.NewValue(tftypes.String, nil), false},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			req := resource.ValidateConfigRequest{Config: tfsdk.Config{
				Schema: s,
				Raw:    tftypes.NewValue(objType, map[string]tftypes.Value{"type": c.typ, "use_backend": c.dependent}),
			}}
			resp := &resource.ValidateConfigResponse{}
			v.ValidateResource(context.Background(), req, resp)
			if got := resp.Diagnostics.HasError(); got != c.wantErr {
				t.Errorf("HasError() = %v, want %v: %v", got, c.wantErr, resp.Diagnostics)
			}
		})
	}
}
