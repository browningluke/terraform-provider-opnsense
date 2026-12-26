package bind

import (
	"regexp"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/bind"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type aclResourceModel struct {
	Enabled  types.Bool   `tfsdk:"enabled"`
	Name     types.String `tfsdk:"name"`
	Networks types.Set    `tfsdk:"networks"`

	Id types.String `tfsdk:"id"`
}

func aclResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A BIND access control list (Services > BIND > Configuration > ACLs), a named list of networks that zones and the global settings refer to. Requires the `os-bind` plugin.",
		Version:             1,
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether to enable this ACL. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Set the name for this ACL: 1 to 32 characters from `0-9`, `a-z`, `A-Z`, `_` and `-`. The built-in names `any`, `localhost`, `localnets` and `none` can't be used.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^[0-9a-zA-Z_\-]{1,32}$`),
						"must be 1 to 32 characters from 0-9, a-z, A-Z, _ and -"),
					stringvalidator.NoneOf("any", "localhost", "localnets", "none"),
				},
			},
			"networks": schema.SetAttribute{
				MarkdownDescription: "List of networks for this ACL (e.g. `192.168.1.0/24`).",
				Required:            true,
				ElementType:         types.StringType,
				Validators:          []validator.Set{setvalidator.SizeAtLeast(1)},
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the ACL.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertAclSchemaToStruct(d *aclResourceModel) (*bind.Acl, error) {
	return &bind.Acl{
		Enabled:  tools.BoolToString(d.Enabled.ValueBool()),
		Name:     d.Name.ValueString(),
		Networks: api.SelectedMapList(tools.SetToStringSlice(d.Networks)),
	}, nil
}

func convertAclStructToSchema(d *bind.Acl) (*aclResourceModel, error) {
	return &aclResourceModel{
		Enabled:  types.BoolValue(tools.StringToBool(d.Enabled)),
		Name:     types.StringValue(d.Name),
		Networks: tools.StringSliceToSet(d.Networks),
	}, nil
}
