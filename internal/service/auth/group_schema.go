package auth

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/auth"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type groupResourceModel struct {
	Name           types.String `tfsdk:"name"`
	Description    types.String `tfsdk:"description"`
	Privileges     types.Set    `tfsdk:"privileges"`
	Members        types.Set    `tfsdk:"members"`
	SourceNetworks types.Set    `tfsdk:"source_networks"`
	GroupId        types.String `tfsdk:"gid"`

	Id types.String `tfsdk:"id"`
}

func groupResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Local groups (System > Access > Groups). Members are referenced by user ID (`uid`), so use `opnsense_auth_user.<name>.uid`.",

		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				MarkdownDescription: "Group name, at most 32 characters from letters, digits, `.`, `-` and `_`.",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "You may enter a description here for your reference (not parsed). Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"privileges": schema.SetAttribute{
				MarkdownDescription: "Privilege IDs granted to the group, e.g. `page-diagnostics-arptable`. " +
					"The same data as `opnsense_auth_privilege`: manage each privilege in one place only. Leave unset to leave it unmanaged here.",
				ElementType: types.StringType,
				Optional:    true,
			},
			"members": schema.SetAttribute{
				MarkdownDescription: "List of users that are a member of this group, given as user IDs (`uid`), e.g. `[\"0\"]` for root. Leave unset to leave membership " +
					"unmanaged here, for example when users join through `opnsense_auth_user.group_memberships`.",
				ElementType: types.StringType,
				Optional:    true,
			},
			"source_networks": schema.SetAttribute{
				MarkdownDescription: "List of networks which constrain the membership of this group to their location (e.g. prevent a non admin user from logging in via internet). " +
					"Networks are given in CIDR notation; empty allows any. Defaults to `[]`.",
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Default:     setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"gid": schema.StringAttribute{
				MarkdownDescription: "Numeric group ID assigned by OPNsense.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the group.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func groupDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "Local groups (System > Access > Groups).",

		Attributes: map[string]dschema.Attribute{
			"id": dschema.StringAttribute{
				MarkdownDescription: "UUID of the group.",
				Required:            true,
			},
			"name":            dschema.StringAttribute{MarkdownDescription: "Group name.", Computed: true},
			"description":     dschema.StringAttribute{MarkdownDescription: "You may enter a description here for your reference (not parsed).", Computed: true},
			"privileges":      dschema.SetAttribute{MarkdownDescription: "Privilege IDs granted to the group.", ElementType: types.StringType, Computed: true},
			"members":         dschema.SetAttribute{MarkdownDescription: "List of users that are a member of this group, given as user IDs (`uid`).", ElementType: types.StringType, Computed: true},
			"source_networks": dschema.SetAttribute{MarkdownDescription: "List of networks which constrain the membership of this group to their location.", ElementType: types.StringType, Computed: true},
			"gid":             dschema.StringAttribute{MarkdownDescription: "Numeric group ID.", Computed: true},
		},
	}
}

func convertGroupSchemaToStruct(d *groupResourceModel) (*auth.Group, error) {
	return &auth.Group{
		Name:           d.Name.ValueString(),
		Description:    d.Description.ValueString(),
		Privilege:      managedList(d.Privileges),
		Member:         managedList(d.Members),
		SourceNetworks: api.SelectedMapList(tools.SetToStringSlice(d.SourceNetworks)),
	}, nil
}

// managedList returns nil for a set left unset in config, which Update reads
// as unmanaged, and a non-nil list (possibly empty) otherwise.
func managedList(s types.Set) api.SelectedMapList {
	if s.IsNull() {
		return nil
	}
	return append(api.SelectedMapList{}, tools.SetToStringSlice(s)...)
}

func convertGroupStructToSchema(d *auth.Group) (*groupResourceModel, error) {
	return &groupResourceModel{
		Name:           types.StringValue(d.Name),
		Description:    types.StringValue(d.Description),
		Privileges:     tools.StringSliceToSet(d.Privilege),
		Members:        tools.StringSliceToSet(d.Member),
		SourceNetworks: tools.StringSliceToSet(d.SourceNetworks),
		GroupId:        types.StringValue(d.GroupId),
	}, nil
}

// mergeGroupWriteOnly leaves members and privileges null when they are not
// managed here (prior has a name but the attribute is null). On import, prior has no name yet and the
// live members are kept.
func mergeGroupWriteOnly(prior, read *groupResourceModel) {
	if prior == nil || prior.Name.IsNull() {
		return
	}
	if prior.Members.IsNull() {
		read.Members = types.SetNull(types.StringType)
	}
	if prior.Privileges.IsNull() {
		read.Privileges = types.SetNull(types.StringType)
	}
}
