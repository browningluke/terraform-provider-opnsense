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
			"group": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"port": schema.Int64Attribute{Optional: true, MarkdownDescription: "the port"},
				},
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
	g := ds.Attributes["group"].(dschema.SingleNestedAttribute)
	if !g.Computed {
		t.Errorf("group not Computed")
	}
	if p := g.Attributes["port"].(dschema.Int64Attribute); !p.Computed || p.Required || p.MarkdownDescription != "the port" {
		t.Errorf("group.port = %+v, want Computed with description", p)
	}
}

func TestDataSourceSchemaFromResource_UnsupportedPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected a panic for an unsupported attribute type")
		}
	}()
	DataSourceSchemaFromResource(schema.Schema{Attributes: map[string]schema.Attribute{
		"m": schema.MapAttribute{Optional: true, ElementType: types.StringType},
	}})
}
