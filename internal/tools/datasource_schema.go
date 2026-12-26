package tools

import (
	"fmt"

	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

// DataSourceSchemaFromResource derives a data source schema from a resource
// schema: every attribute becomes Computed, except the top-level ones named in
// required, which become Required inputs (typically "id"). Plan modifiers,
// defaults and validators are dropped. It panics on attribute types it does
// not handle so that a new attribute type fails loudly in tests rather than
// silently.
func DataSourceSchemaFromResource(rs schema.Schema, required ...string) dschema.Schema {
	req := map[string]bool{}
	for _, r := range required {
		req[r] = true
	}
	attrs := map[string]dschema.Attribute{}
	for name, a := range rs.Attributes {
		attrs[name] = dataSourceAttribute(name, a, req[name])
	}
	return dschema.Schema{MarkdownDescription: rs.MarkdownDescription, Attributes: attrs}
}

func dataSourceAttribute(name string, a schema.Attribute, reqd bool) dschema.Attribute {
	desc, comp := a.GetMarkdownDescription(), !reqd
	switch v := a.(type) {
	case schema.StringAttribute:
		return dschema.StringAttribute{MarkdownDescription: desc, Computed: comp, Required: reqd, Sensitive: v.Sensitive}
	case schema.BoolAttribute:
		return dschema.BoolAttribute{MarkdownDescription: desc, Computed: comp, Required: reqd, Sensitive: v.Sensitive}
	case schema.Int64Attribute:
		return dschema.Int64Attribute{MarkdownDescription: desc, Computed: comp, Required: reqd, Sensitive: v.Sensitive}
	case schema.Float64Attribute:
		return dschema.Float64Attribute{MarkdownDescription: desc, Computed: comp, Required: reqd, Sensitive: v.Sensitive}
	case schema.SetAttribute:
		return dschema.SetAttribute{MarkdownDescription: desc, ElementType: v.ElementType, Computed: comp, Required: reqd, Sensitive: v.Sensitive}
	case schema.ListAttribute:
		return dschema.ListAttribute{MarkdownDescription: desc, ElementType: v.ElementType, Computed: comp, Required: reqd, Sensitive: v.Sensitive}
	case schema.MapAttribute:
		return dschema.MapAttribute{MarkdownDescription: desc, ElementType: v.ElementType, Computed: comp, Required: reqd, Sensitive: v.Sensitive}
	case schema.SingleNestedAttribute:
		nested := map[string]dschema.Attribute{}
		for n, na := range v.Attributes {
			nested[n] = dataSourceAttribute(name+"."+n, na, false)
		}
		return dschema.SingleNestedAttribute{MarkdownDescription: desc, Computed: comp, Required: reqd, Sensitive: v.Sensitive, Attributes: nested}
	case schema.SetNestedAttribute:
		nested := map[string]dschema.Attribute{}
		for n, na := range v.NestedObject.Attributes {
			nested[n] = dataSourceAttribute(name+"."+n, na, false)
		}
		return dschema.SetNestedAttribute{MarkdownDescription: desc, Computed: comp, Required: reqd, Sensitive: v.Sensitive,
			NestedObject: dschema.NestedAttributeObject{Attributes: nested}}
	default:
		panic(fmt.Sprintf("DataSourceSchemaFromResource: attribute %q has unsupported type %T", name, a))
	}
}
