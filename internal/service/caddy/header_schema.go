package caddy

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/caddy"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type headerResourceModel struct {
	Directive   types.String `tfsdk:"directive"`
	Name        types.String `tfsdk:"name"`
	Value       types.String `tfsdk:"value"`
	Replace     types.String `tfsdk:"replace"`
	Defer       types.Bool   `tfsdk:"defer"`
	Description types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func headerResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A Caddy HTTP header rule (Services > Caddy Web Server > Reverse Proxy > Headers). Requires the `os-caddy` plugin.",
		Attributes: map[string]schema.Attribute{
			"directive":   optString("\"header_up\" sets, adds (with the \"+\" prefix), deletes (with the \"-\" prefix), or performs a replacement (by using two arguments, a search and replacement) in a request header going upstream to the backend. \"header_down\" sets, adds (with the \"+\" prefix), deletes (with the \"-\" prefix), or performs a replacement (by using two arguments, a search and replacement) in a response header coming downstream from the backend. Client response \"header\" manipulates the response sent to the client at domain level. One of `header_up`, `header_down`, `header`.", "header_up", stringvalidator.OneOf("header_up", "header_down", "header")),
			"name":        schema.StringAttribute{MarkdownDescription: "Enter a header, for example \"Host\". Use the \"+\" or \"-\" prefix to add or remove this header, for example \"-Host\" or \"+Host\". A suffix match like \"-Host-*\" is also supported. For domain response headers, use \"?\" to set a default value. Enable Defer to apply the operation when the response is written to the client. To replace a header, use \"Host\" without \"+\" or \"-\".", Required: true},
			"value":       optString("Enter a value for the selected header. One of the most common options is \"{upstream_hostport}\". It is also possible to use a regular expression to search for a specific value in a header. For example: \"^prefix-([A-Za-z0-9]*)$\" which uses the regular expression language RE2 included in Go.", ""),
			"replace":     optString("If a regular expression is used to search for a Header Value, the replacement string can be set here. For example: \"replaced-$1-suffix\" which expands the replacement string, allowing the use of captured values, \"$1\" being the first capture group.", ""),
			"defer":       optBool("Apply the response header operation when the response is written to the client. Deleting a header or setting a default value already enables deferred execution automatically. OPNsense 26.7 and later.", false),
			"description": optString("Enter a description for this header.", ""),
			"id":          schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the header.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertHeaderSchemaToStruct(d *headerResourceModel) (*caddy.Header, error) {
	return &caddy.Header{
		HeaderUpDown:  api.SelectedMap(d.Directive.ValueString()),
		HeaderType:    d.Name.ValueString(),
		HeaderValue:   d.Value.ValueString(),
		HeaderReplace: d.Replace.ValueString(),
		HeaderDefer:   tools.BoolToString(d.Defer.ValueBool()),
		Description:   d.Description.ValueString(),
	}, nil
}

func convertHeaderStructToSchema(d *caddy.Header) (*headerResourceModel, error) {
	return &headerResourceModel{
		Directive:   types.StringValue(d.HeaderUpDown.String()),
		Name:        types.StringValue(d.HeaderType),
		Value:       types.StringValue(d.HeaderValue),
		Replace:     types.StringValue(d.HeaderReplace),
		Defer:       types.BoolValue(tools.StringToBool(d.HeaderDefer)),
		Description: types.StringValue(d.Description),
	}, nil
}
