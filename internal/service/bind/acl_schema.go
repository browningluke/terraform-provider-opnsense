package bind

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/bind"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"regexp"
)

// aclResourceModel describes the resource data model.
type aclResourceModel struct {
	Enabled  types.Bool   `tfsdk:"enabled"`
	Name     types.String `tfsdk:"name"`
	Networks types.Set    `tfsdk:"networks"`

	Id types.String `tfsdk:"id"`
}

func aclResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "BIND access control lists define named groups of networks that can be referenced by `opnsense_bind_domain` (`allow_query` / `allow_transfer`). Requires the `os-bind` plugin.",
		Version:             1,

		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether to enable this ACL. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the ACL, 1 to 32 characters from `0-9`, `a-z`, `A-Z`, `_` and `-`. The built-in names `any`, `localhost`, `localnets` and `none` cannot be used.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^[0-9a-zA-Z_\-]{1,32}$`),
						"must be 1 to 32 characters from 0-9, a-z, A-Z, _ and -"),
					stringvalidator.NoneOf("any", "localhost", "localnets", "none"),
				},
			},
			"networks": schema.SetAttribute{
				MarkdownDescription: "Set of networks (e.g. `\"192.168.1.0/24\"`) that belong to this ACL.",
				Required:            true,
				ElementType:         types.StringType,
				Validators: []validator.Set{
					setvalidator.SizeAtLeast(1),
				},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the ACL.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func aclDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "BIND access control lists define named groups of networks that can be referenced by BIND domains. Requires the `os-bind` plugin.",

		Attributes: map[string]dschema.Attribute{
			"id": dschema.StringAttribute{
				MarkdownDescription: "UUID of the ACL.",
				Required:            true,
			},
			"enabled": dschema.BoolAttribute{
				MarkdownDescription: "Whether this ACL is enabled.",
				Computed:            true,
			},
			"name": dschema.StringAttribute{
				MarkdownDescription: "Name of the ACL.",
				Computed:            true,
			},
			"networks": dschema.SetAttribute{
				MarkdownDescription: "Set of networks that belong to this ACL.",
				Computed:            true,
				ElementType:         types.StringType,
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
