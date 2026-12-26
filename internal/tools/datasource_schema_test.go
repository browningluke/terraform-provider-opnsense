package tools

import (
	"testing"

	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestDataSourceSchemaFromResource(t *testing.T) {
	rs := schema.Schema{
		MarkdownDescription: "res",
		Attributes: map[string]schema.Attribute{
			"id":     schema.StringAttribute{Computed: true, MarkdownDescription: "the id"},
			"secret": schema.StringAttribute{Optional: true, Sensitive: true},
			"on":     schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
			"tags":   schema.SetAttribute{Optional: true, ElementType: types.StringType},
			"params": schema.MapAttribute{Optional: true, Sensitive: true, ElementType: types.StringType},
			"group": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"port": schema.Int64Attribute{Optional: true, MarkdownDescription: "the port"},
				},
			},
			"routes": schema.SetNestedAttribute{
				Optional: true,
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"via": schema.StringAttribute{Required: true},
				}},
			},
		},
	}

	ds := DataSourceSchemaFromResource(rs, "id")

	if ds.MarkdownDescription != "res" {
		t.Errorf("description = %q", ds.MarkdownDescription)
	}
	if id := ds.Attributes["id"].(dschema.StringAttribute); !id.Required || id.Computed || id.MarkdownDescription != "the id" {
		t.Errorf("id = %+v, want Required only, description kept", id)
	}
	if s := ds.Attributes["secret"].(dschema.StringAttribute); !s.Computed || !s.Sensitive {
		t.Errorf("secret = %+v, want Computed and Sensitive", s)
	}
	if b := ds.Attributes["on"].(dschema.BoolAttribute); !b.Computed || b.Optional {
		t.Errorf("on = %+v, want Computed only", b)
	}
	if s := ds.Attributes["tags"].(dschema.SetAttribute); !s.Computed || s.ElementType != types.StringType {
		t.Errorf("tags = %+v, want Computed set of strings", s)
	}
	if m := ds.Attributes["params"].(dschema.MapAttribute); !m.Computed || !m.Sensitive || m.ElementType != types.StringType {
		t.Errorf("params = %+v, want Computed and Sensitive map of strings", m)
	}
	g := ds.Attributes["group"].(dschema.SingleNestedAttribute)
	if !g.Computed {
		t.Errorf("group not Computed")
	}
	if p := g.Attributes["port"].(dschema.Int64Attribute); !p.Computed || p.Required || p.MarkdownDescription != "the port" {
		t.Errorf("group.port = %+v, want Computed with description", p)
	}
	r := ds.Attributes["routes"].(dschema.SetNestedAttribute)
	if v := r.NestedObject.Attributes["via"].(dschema.StringAttribute); !r.Computed || !v.Computed || v.Required {
		t.Errorf("routes = %+v, want Computed set with Computed via", r)
	}
}

func TestDataSourceSchemaFromResource_UnsupportedPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected a panic for an unsupported attribute type")
		}
	}()
	DataSourceSchemaFromResource(schema.Schema{Attributes: map[string]schema.Attribute{
		"n": schema.ListNestedAttribute{Optional: true, NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{}}},
	}})
}
