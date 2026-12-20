package caddy

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/caddy"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type basicAuthResourceModel struct {
	Username      types.String `tfsdk:"username"`
	HashAlgorithm types.String `tfsdk:"hash_algorithm"`
	Password      types.String `tfsdk:"password"`
	Description   types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func basicAuthResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A Caddy basic auth user (Services > Caddy Web Server > Reverse Proxy > Access > Basic Auth). Requires the `os-caddy` plugin.",
		Attributes: map[string]schema.Attribute{
			"username":       schema.StringAttribute{MarkdownDescription: "Enter a username. Afterwards, select it in a \"Domain\" or \"Subdomain\" to restrict access with Basic Auth.", Required: true},
			"hash_algorithm": schema.StringAttribute{MarkdownDescription: "Select the password hash algorithm. All users added to the same domain, subdomain or handler must use the same hash algorithm. One of `argon2id`, `bcrypt`. OPNsense 26.7 and later. Defaults to `bcrypt` where OPNsense has the field.", Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, Validators: []validator.String{stringvalidator.OneOf("argon2id", "bcrypt")}},
			"password":       schema.StringAttribute{MarkdownDescription: "Enter a password. It will be hashed with the selected algorithm. It can only be set and changed but will not be visible anymore.", Required: true, Sensitive: true},
			"description":    optString("Enter a description for this user.", ""),
			"id":             schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the basic auth.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertBasicAuthSchemaToStruct(d *basicAuthResourceModel) (*caddy.BasicAuth, error) {
	return &caddy.BasicAuth{
		User:          d.Username.ValueString(),
		HashAlgorithm: api.SelectedMap(stringOr(d.HashAlgorithm, "bcrypt")),
		Password:      d.Password.ValueString(),
		Description:   d.Description.ValueString(),
	}, nil
}

func convertBasicAuthStructToSchema(d *caddy.BasicAuth) (*basicAuthResourceModel, error) {
	return &basicAuthResourceModel{
		Username:      types.StringValue(d.User),
		HashAlgorithm: types.StringValue(d.HashAlgorithm.String()),
		Password:      types.StringValue(d.Password),
		Description:   types.StringValue(d.Description),
	}, nil
}
