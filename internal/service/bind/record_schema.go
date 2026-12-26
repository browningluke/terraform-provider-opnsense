package bind

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/bind"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type recordResourceModel struct {
	Enabled types.Bool   `tfsdk:"enabled"`
	Domain  types.String `tfsdk:"domain"`
	Name    types.String `tfsdk:"name"`
	Type    types.String `tfsdk:"type"`
	Value   types.String `tfsdk:"value"`

	Id types.String `tfsdk:"id"`
}

func recordResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A record in a BIND primary zone (Services > BIND > Configuration > Records). Requires the `os-bind` plugin. OPNsense raises the zone's serial whenever a record changes.",
		Version:             1,
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether to enable this record. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"domain": schema.StringAttribute{
				MarkdownDescription: "ID of the `opnsense_bind_domain` zone for this record.",
				Required:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Set the name for this record, relative to the zone (e.g. `www`), or `@` for the zone apex. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "Set the type for this record. One of `A`, `AAAA`, `CAA`, `CNAME`, `DNAME`, `DNSKEY`, `DS`, `HTTPS`, `MX`, `NAPTR`, `NS`, `PTR`, `RP`, `RRSIG`, `SRV`, `SSHFP`, `SVCB`, `TLSA`, `TXT`; `NAPTR` needs the os-bind version shipped with OPNsense 26.7 or later. Defaults to `\"A\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("A"),
				Validators: []validator.String{stringvalidator.OneOf(
					"A", "AAAA", "CAA", "CNAME", "DNAME", "DNSKEY", "DS", "HTTPS", "MX", "NAPTR",
					"NS", "PTR", "RP", "RRSIG", "SRV", "SSHFP", "SVCB", "TLSA", "TXT",
				)},
			},
			"value": schema.StringAttribute{
				MarkdownDescription: "Set the value for this record, in zone file syntax (e.g. `192.0.2.10` or `10 mail.example.com.`).",
				Required:            true,
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the record.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertRecordSchemaToStruct(d *recordResourceModel) (*bind.Record, error) {
	return &bind.Record{
		Domain:  api.SelectedMap(d.Domain.ValueString()),
		Enabled: tools.BoolToString(d.Enabled.ValueBool()),
		Name:    d.Name.ValueString(),
		Type:    api.SelectedMap(d.Type.ValueString()),
		Value:   d.Value.ValueString(),
	}, nil
}

func convertRecordStructToSchema(d *bind.Record) (*recordResourceModel, error) {
	return &recordResourceModel{
		Enabled: types.BoolValue(tools.StringToBool(d.Enabled)),
		Domain:  types.StringValue(d.Domain.String()),
		Name:    types.StringValue(d.Name),
		Type:    types.StringValue(d.Type.String()),
		Value:   types.StringValue(d.Value),
	}, nil
}
