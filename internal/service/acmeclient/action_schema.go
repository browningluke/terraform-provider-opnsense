package acmeclient

import (
	"github.com/browningluke/opnsense-go/pkg/acmeclient"
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type actionResourceModel struct {
	Enabled     types.Bool   `tfsdk:"enabled"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Type        types.String `tfsdk:"type"`
	Parameters  types.Map    `tfsdk:"parameters"`

	Id types.String `tfsdk:"id"`
}

// isActionParameter reports whether an OPNsense action field belongs to one automation type.
func isActionParameter(k string) bool {
	switch k {
	case "id", "enabled", "name", "description", "type":
		return false
	}
	return true
}

func actionResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "An ACME client automation (Services > ACME Client > Automations), run after a certificate is issued or renewed. Requires the `os-acme-client` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled":     optBool("Enable this automation.", true),
			"name":        schema.StringAttribute{MarkdownDescription: "Name to identify this automation.", Required: true},
			"description": optString("Description for this automation.", ""),
			"type": schema.StringAttribute{
				MarkdownDescription: "Pre-defined command for this automation. One of `configd_restart_gui`, `configd_restart_haproxy`, `configd_restart_nginx`, `configd_reload_caddy`, `configd_upload_sftp`, `configd_remote_ssh`, `configd_generic`, `acme_fritzbox`, `acme_panos`, `acme_proxmoxbs`, `acme_proxmoxve`, `acme_ruckus`, `acme_vault`, `acme_synology_dsm`, `acme_truenas`, `acme_truenas_ws`, `acme_truenas_websocat`, `acme_zyxel_gs1900`, `acme_unifi`, `acme_jetkvm`.",
				Required:            true,
				Validators: []validator.String{stringvalidator.OneOf("configd_restart_gui", "configd_restart_haproxy", "configd_restart_nginx", "configd_reload_caddy",
					"configd_upload_sftp", "configd_remote_ssh", "configd_generic", "acme_fritzbox", "acme_panos", "acme_proxmoxbs", "acme_proxmoxve",
					"acme_ruckus", "acme_vault", "acme_synology_dsm", "acme_truenas", "acme_truenas_ws", "acme_truenas_websocat", "acme_zyxel_gs1900",
					"acme_unifi", "acme_jetkvm")},
			},
			"parameters": parametersAttribute("The settings of the selected automation type, keyed by their OPNsense field name, for example `{ configd_generic_command = \"webgui restart\" }` for `configd_generic` or `{ sftp_host = \"...\", sftp_user = \"...\" }` for `configd_upload_sftp`. Field names are listed in the plugin's model (`AcmeClient.xml`). Some hold passwords or API keys and the API returns them in plain text, so the map is sensitive."),
			"id":         idAttribute("automation"),
		},
	}
}

func convertActionSchemaToStruct(d *actionResourceModel) (*acmeclient.Action, error) {
	v := &acmeclient.Action{
		Enabled:     tools.BoolToString(d.Enabled.ValueBool()),
		Name:        d.Name.ValueString(),
		Description: d.Description.ValueString(),
		Type:        api.SelectedMap(d.Type.ValueString()),
	}
	return v, setParameters(d.Parameters, v, isActionParameter)
}

func convertActionStructToSchema(d *acmeclient.Action) (*actionResourceModel, error) {
	return &actionResourceModel{
		Enabled:     types.BoolValue(tools.StringToBool(d.Enabled)),
		Name:        types.StringValue(d.Name),
		Description: types.StringValue(d.Description),
		Type:        types.StringValue(d.Type.String()),
		Parameters:  getParameters(d, isActionParameter),
	}, nil
}
