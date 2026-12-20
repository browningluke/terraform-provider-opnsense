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

type accessListResourceModel struct {
	Name                types.String `tfsdk:"name"`
	ClientIPs           types.Set    `tfsdk:"client_ips"`
	Invert              types.Bool   `tfsdk:"invert"`
	HTTPResponseCode    types.Int64  `tfsdk:"http_response_code"`
	HTTPResponseMessage types.String `tfsdk:"http_response_message"`
	RequestMatcher      types.String `tfsdk:"request_matcher"`
	Description         types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func accessListResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A Caddy access list (Services > Caddy Web Server > Reverse Proxy > Access > Access Lists). Requires the `os-caddy` plugin.",
		Attributes: map[string]schema.Attribute{
			"name":                  schema.StringAttribute{MarkdownDescription: "Enter a name for this access list.", Required: true},
			"client_ips":            schema.SetAttribute{MarkdownDescription: "Enter the client IP addresses or networks for this access list. Accepts multiple IPv4/IPv6 addresses or networks.", ElementType: types.StringType, Required: true},
			"invert":                optBool("If checked, the access list logic will be inverted (i.e., the listed IPs will be blocked instead of allowed).", false),
			"http_response_code":    optInt("Set a custom HTTP response code that should be returned to the requesting client when the access list does not match. If empty, the connection is aborted with no response."),
			"http_response_message": optString("Set a custom HTTP response message in addition to the HTTP response code. If empty, the default HTTP response message for the chosen HTTP response code will be used.", ""),
			"request_matcher":       optString("Set the request matcher that will be applied to this access list. One of `client_ip`, `remote_ip`.", "client_ip", stringvalidator.OneOf("client_ip", "remote_ip")),
			"description":           optString("Enter a description for this access list.", ""),
			"id":                    schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the access list.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertAccessListSchemaToStruct(d *accessListResourceModel) (*caddy.AccessList, error) {
	return &caddy.AccessList{
		Name:                d.Name.ValueString(),
		ClientIps:           api.SelectedMapList(tools.SetToStringSlice(d.ClientIPs)),
		Invert:              tools.BoolToString(d.Invert.ValueBool()),
		HttpResponseCode:    intOrEmpty(d.HTTPResponseCode),
		HttpResponseMessage: d.HTTPResponseMessage.ValueString(),
		RequestMatcher:      api.SelectedMap(d.RequestMatcher.ValueString()),
		Description:         d.Description.ValueString(),
	}, nil
}

func convertAccessListStructToSchema(d *caddy.AccessList) (*accessListResourceModel, error) {
	return &accessListResourceModel{
		Name:                types.StringValue(d.Name),
		ClientIPs:           tools.StringSliceToSet(d.ClientIps),
		Invert:              types.BoolValue(tools.StringToBool(d.Invert)),
		HTTPResponseCode:    tools.StringToInt64Null(d.HttpResponseCode),
		HTTPResponseMessage: types.StringValue(d.HttpResponseMessage),
		RequestMatcher:      types.StringValue(d.RequestMatcher.String()),
		Description:         types.StringValue(d.Description),
	}, nil
}
