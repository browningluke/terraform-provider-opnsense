package auth

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/errs"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type userApiKeyResourceModel struct {
	Username types.String `tfsdk:"username"`
	Key      types.String `tfsdk:"key"`
	Secret   types.String `tfsdk:"secret"`
	Id       types.String `tfsdk:"id"`
}

func userApiKeyResourceSchema() schema.Schema {
	computed := func(desc string, sensitive bool) schema.StringAttribute {
		return schema.StringAttribute{
			MarkdownDescription: desc,
			Computed:            true,
			Sensitive:           sensitive,
			PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		}
	}
	return schema.Schema{
		MarkdownDescription: "API key of a local user (System > Access > Users, API keys). The key authenticates with the " +
			"privileges of its user. OPNsense generates the key and secret and returns the secret only once, when the key " +
			"is created, so this resource can't change a key: any change creates a new one. Deleting the user also " +
			"deletes its keys.",
		Attributes: map[string]schema.Attribute{
			"username": schema.StringAttribute{
				MarkdownDescription: "Login name of the user the key belongs to (`opnsense_auth_user.<name>.name`). " +
					"Changing it forces a new key.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"key": computed("API key, sent as the user name in HTTP basic authentication.", false),
			"secret": computed("API secret, sent as the password in HTTP basic authentication. OPNsense returns it "+
				"only when the key is created, so it is null after import and in the data source.", true),
			"id": computed("Key ID OPNsense uses to delete the key (the base64 encoding of `key`). Use it to import.", false),
		},
	}
}

// userApiKeyDefinition is opnsense_auth_user_api_key. The OPNsense and
// Terraform types are the same: FromModel returns the plan itself, so Create
// can store the secret, which OPNsense returns only from add_api_key, in it.
// MergeWriteOnly then keeps it from the plan or state on every read.
var userApiKeyDefinition = generic.Definition[userApiKeyResourceModel, userApiKeyResourceModel]{
	ServiceName: "auth",
	TypeName:    "user_api_key",

	ResourceSchema:   userApiKeyResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(userApiKeyResourceSchema(), "id"),

	FromModel: func(m *userApiKeyResourceModel) (*userApiKeyResourceModel, error) { return m, nil },
	ToModel:   func(m *userApiKeyResourceModel) (*userApiKeyResourceModel, error) { return m, nil },

	GetID: func(m *userApiKeyResourceModel) types.String { return m.Id },
	SetID: func(m *userApiKeyResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, m *userApiKeyResourceModel) (string, error) {
		res, err := c.Auth().UserAddApiKey(ctx, m.Username.ValueString())
		if err != nil {
			return "", err
		}
		if res.Result != "ok" {
			return "", fmt.Errorf("OPNsense did not create an API key for user %q: result %q", m.Username.ValueString(), res.Result)
		}
		m.Secret = types.StringValue(res.Secret)
		// OPNsense's key ID is base64(key) (ApiKeyField::all); the read-back checks it.
		return base64.StdEncoding.EncodeToString([]byte(res.Key)), nil
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*userApiKeyResourceModel, error) {
		res, err := c.Auth().UserGetAllApiKeys(ctx)
		if err != nil {
			return nil, err
		}
		for _, k := range res.Rows {
			if k.Id == id {
				return &userApiKeyResourceModel{
					Username: types.StringValue(k.Username),
					Key:      types.StringValue(k.Key),
					Secret:   types.StringNull(),
					Id:       types.StringValue(k.Id),
				}, nil
			}
		}
		return nil, errs.ErrNotFound
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		res, err := c.Auth().UserDeleteApiKey(ctx, id)
		if err != nil {
			return err
		}
		// "not found": already gone, e.g. deleted with its user.
		if res.Result != "deleted" && res.Result != "not found" {
			return fmt.Errorf("OPNsense did not delete API key: result %q", res.Result)
		}
		return nil
	},

	MergeWriteOnly: func(prior, read *userApiKeyResourceModel) { read.Secret = prior.Secret },
}
