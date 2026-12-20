package openvpn

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/openvpn"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// staticKeyResourceModel describes the resource data model.
type staticKeyResourceModel struct {
	Mode         types.String `tfsdk:"mode"`
	Key          types.String `tfsdk:"key"`
	KeyWO        types.String `tfsdk:"key_wo"`
	KeyWOVersion types.Int64  `tfsdk:"key_wo_version"`
	Description  types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func staticKeyResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "OpenVPN static keys are pre-shared TLS or static keys used by OpenVPN instances for `tls-auth`, `tls-crypt`, `tls-crypt-v2` or peer-to-peer secret authentication.",

		Attributes: map[string]schema.Attribute{
			"mode": schema.StringAttribute{
				MarkdownDescription: "The static-key mode. One of `auth`, `crypt`, or `crypt-v2`. Defaults to `crypt`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("crypt"),
				Validators: []validator.String{
					stringvalidator.OneOf("auth", "crypt", "crypt-v2"),
				},
			},
			"key": schema.StringAttribute{
				MarkdownDescription: "The static key payload. Use the OpenVPN-formatted key (e.g. output of `openvpn --genkey secret`). Exactly one of `key` and `key_wo` is required.",
				Optional:            true,
				Sensitive:           true,
				Validators: []validator.String{
					stringvalidator.ExactlyOneOf(path.MatchRoot("key_wo")),
				},
			},
			"key_wo": schema.StringAttribute{
				MarkdownDescription: "The static key payload, as a write-only value that Terraform never stores in the plan or state. Accepts ephemeral values such as `ephemeral.opnsense_openvpn_generate_key`. Terraform only sends it when the resource is created or updated, so change `key_wo_version` to replace the key. Requires Terraform 1.11 or later.",
				Optional:            true,
				Sensitive:           true,
				WriteOnly:           true,
			},
			"key_wo_version": schema.Int64Attribute{
				MarkdownDescription: "Any number; change it to send `key_wo` again and replace the key in OPNsense.",
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.AlsoRequires(path.MatchRoot("key_wo")),
				},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Description for this static key.",
				Required:            true,
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the static key.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func staticKeyDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "OpenVPN static keys are pre-shared TLS or static keys used by OpenVPN instances.",

		Attributes: map[string]dschema.Attribute{
			"id": dschema.StringAttribute{
				MarkdownDescription: "UUID of the resource.",
				Required:            true,
			},
			"mode": dschema.StringAttribute{
				MarkdownDescription: "The static-key mode.",
				Computed:            true,
			},
			"key": dschema.StringAttribute{
				MarkdownDescription: "The static key payload.",
				Computed:            true,
				Sensitive:           true,
			},
			"key_wo":         dschema.StringAttribute{MarkdownDescription: "Always null; write-only in the resource.", Computed: true, Sensitive: true},
			"key_wo_version": dschema.Int64Attribute{MarkdownDescription: "Always null; only used by the resource.", Computed: true},
			"description": dschema.StringAttribute{
				MarkdownDescription: "Description for this static key.",
				Computed:            true,
			},
		},
	}
}

func convertStaticKeySchemaToStruct(d *staticKeyResourceModel) (*openvpn.StaticKey, error) {
	key := d.Key.ValueString()
	if !d.KeyWO.IsNull() {
		key = d.KeyWO.ValueString()
	}
	return &openvpn.StaticKey{
		Mode:        api.SelectedMap(d.Mode.ValueString()),
		Key:         key,
		Description: d.Description.ValueString(),
	}, nil
}

func convertStaticKeyStructToSchema(d *openvpn.StaticKey) (*staticKeyResourceModel, error) {
	return &staticKeyResourceModel{
		Mode:        types.StringValue(d.Mode.String()),
		Key:         types.StringValue(d.Key),
		Description: types.StringValue(d.Description),
	}, nil
}

// mergeStaticKeyWriteOnly keeps key_wo_version, which OPNsense doesn't store,
// and keeps the key out of state when it is set through key_wo. On import,
// prior has no description yet and the key is read.
func mergeStaticKeyWriteOnly(prior, read *staticKeyResourceModel) {
	if prior == nil {
		return
	}
	read.KeyWOVersion = prior.KeyWOVersion
	if prior.Key.IsNull() && !prior.Description.IsNull() {
		read.Key = types.StringNull()
	}
}
