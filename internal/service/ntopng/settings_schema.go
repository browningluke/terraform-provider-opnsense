package ntopng

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/ntopng"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "ntopng_settings"

type settingsResourceModel struct {
	Enabled     types.Bool   `tfsdk:"enabled"`
	Interfaces  types.Set    `tfsdk:"interfaces"`
	HTTPPort    types.Int64  `tfsdk:"http_port"`
	HTTPSPort   types.Int64  `tfsdk:"https_port"`
	Certificate types.String `tfsdk:"certificate"`
	DNSMode     types.Int64  `tfsdk:"dns_mode"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	keepInt := func(desc string, v ...validator.Int64) schema.Int64Attribute {
		return schema.Int64Attribute{MarkdownDescription: desc + " Unset keeps the current value.", Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}, Validators: v}
	}
	return schema.Schema{
		MarkdownDescription: "ntopng general settings (Services > ntopng > Settings). Requires the `os-ntopng` plugin; ntopng also needs Redis (`opnsense_redis_settings`) to run. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + settingsID + "\"`); " +
			"destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{MarkdownDescription: "This will activate ntopng. Unset keeps the current value.", Optional: true, Computed: true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}},
			"interfaces": schema.SetAttribute{MarkdownDescription: "Select the interface to listen to. Set to none if you want to choose the interface via ntopng UI. Interface identifiers such as `lan` or `opt1`. Unset keeps the current value.",
				ElementType: types.StringType, Optional: true, Computed: true, PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()}},
			"http_port":  keepInt("HTTP Port this service listens on.", int64validator.Between(1, 65535)),
			"https_port": keepInt("HTTPS Port this service listens on. If you enable HTTPS you will be redirected from HTTP to HTTPS. Requires `certificate`. `-1` disables HTTPS.", int64validator.Between(-1, 65535)),
			"certificate": schema.StringAttribute{MarkdownDescription: "Set the certificate to use for HTTPS connections. The `ref_id` of an `opnsense_trust_cert`; empty when HTTPS is off. Unset keeps the current value.",
				Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"dns_mode": keepInt("Sets the DNS resolution mode: `0` decode DNS responses and resolve only local numeric IPs, `1` decode DNS responses and resolve all numeric IPs, "+
				"`2` decode DNS responses and do not resolve numeric IPs, `3` do not decode DNS responses and do not resolve numeric IPs, `-1` none (ntopng's default).", int64validator.Between(-1, 3)),
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + settingsID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*ntopng.General, error) {
	return &ntopng.General{
		Enabled:   tools.BoolToString(d.Enabled.ValueBool()),
		Interface: api.SelectedMapList(tools.SetToStringSlice(d.Interfaces)),
		HttpPort:  tools.Int64ToStringNegative(d.HTTPPort.ValueInt64()),
		HttpsPort: tools.Int64ToStringNegative(d.HTTPSPort.ValueInt64()),
		Cert:      api.SelectedMap(d.Certificate.ValueString()),
		DnsMode:   api.SelectedMap(tools.Int64ToStringNegative(d.DNSMode.ValueInt64())),
	}, nil
}

func convertSettingsStructToSchema(d *ntopng.General) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		Enabled:     types.BoolValue(tools.StringToBool(d.Enabled)),
		Interfaces:  tools.StringSliceToSet(d.Interface),
		HTTPPort:    types.Int64Value(tools.StringToInt64(d.HttpPort)),
		HTTPSPort:   types.Int64Value(tools.StringToInt64(d.HttpsPort)),
		Certificate: types.StringValue(d.Cert.String()),
		DNSMode:     types.Int64Value(tools.StringToInt64(d.DnsMode.String())),
		Id:          types.StringValue(settingsID),
	}, nil
}
