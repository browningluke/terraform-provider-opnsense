package acmeclient

import (
	"github.com/browningluke/opnsense-go/pkg/acmeclient"
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type settingsResourceModel struct {
	Enabled            types.Bool   `tfsdk:"enabled"`
	AutoRenewal        types.Bool   `tfsdk:"auto_renewal"`
	ChallengePort      types.Int64  `tfsdk:"challenge_port"`
	TLSChallengePort   types.Int64  `tfsdk:"tls_challenge_port"`
	RestartTimeout     types.Int64  `tfsdk:"restart_timeout"`
	HAProxyIntegration types.Bool   `tfsdk:"haproxy_integration"`
	LogLevel           types.String `tfsdk:"log_level"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "ACME client settings (Services > ACME Client > Settings). Requires the `os-acme-client` plugin. This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"acmeclient_settings\"`); destroying it only removes it from state. Every apply also runs the GUI's follow-up steps: it reconfigures the service, then adds or removes the auto-renewal cron job and the HAProxy integration objects to match these settings.",
		Attributes: map[string]schema.Attribute{
			"enabled":             keepBool("Enable ACME client plugin."),
			"auto_renewal":        keepBool("Enable automatic renewal for certificates to prevent expiration. This will add a cron job to the system."),
			"challenge_port":      keepInt("When using HTTP-01 as challenge type, a local webserver is used to provide acme challenge data to the ACME CA. The local webserver is NOT directly exposed to the outside and should NOT use port 80 or any other well-known port. This setting allows you to change the local port of this webserver in case it interferes with another local service. OPNsense defaults to `43580`."),
			"tls_challenge_port":  keepInt("The service port when using TLS-ALPN-01 as challenge type. It works similar to the HTTP-01 challenge type. OPNsense defaults to `43581`."),
			"restart_timeout":     keepInt("The maximum time in seconds to wait for an automation to complete. When the timeout is reached the command is forcefully aborted. OPNsense defaults to `600`."),
			"haproxy_integration": keepBool("Enable automatic integration with the OPNsense HAProxy plugin. Requires that the OPNsense HAProxy plugin is installed. This will automatically add the required backend, server, action and ACL for you. This only works for HTTP-01 validation and HAProxy frontends running in http mode."),
			"log_level":           keepString("Specifies the log level for acme.sh. One of `normal`, `extended`, `debug`, `debug2`, `debug3`.", stringvalidator.OneOf("normal", "extended", "debug", "debug2", "debug3")),
			"id":                  schema.StringAttribute{Computed: true, MarkdownDescription: "Always `acmeclient_settings`.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*acmeclient.Settings, error) {
	return &acmeclient.Settings{
		Enabled:            tools.BoolToString(d.Enabled.ValueBool()),
		AutoRenewal:        tools.BoolToString(d.AutoRenewal.ValueBool()),
		ChallengePort:      tools.Int64ToString(d.ChallengePort.ValueInt64()),
		TlsChallengePort:   tools.Int64ToString(d.TLSChallengePort.ValueInt64()),
		RestartTimeout:     tools.Int64ToString(d.RestartTimeout.ValueInt64()),
		HaproxyIntegration: tools.BoolToString(d.HAProxyIntegration.ValueBool()),
		LogLevel:           api.SelectedMap(d.LogLevel.ValueString()),
	}, nil
}

func convertSettingsStructToSchema(d *acmeclient.Settings) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		Enabled:            types.BoolValue(tools.StringToBool(d.Enabled)),
		AutoRenewal:        types.BoolValue(tools.StringToBool(d.AutoRenewal)),
		ChallengePort:      types.Int64Value(tools.StringToInt64(d.ChallengePort)),
		TLSChallengePort:   types.Int64Value(tools.StringToInt64(d.TlsChallengePort)),
		RestartTimeout:     types.Int64Value(tools.StringToInt64(d.RestartTimeout)),
		HAProxyIntegration: types.BoolValue(tools.StringToBool(d.HaproxyIntegration)),
		LogLevel:           types.StringValue(d.LogLevel.String()),
	}, nil
}
