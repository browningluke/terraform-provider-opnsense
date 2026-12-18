package bind

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/bind"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// recordTypes are the record types accepted by the os-bind Record model.
var recordTypes = []string{
	"A", "AAAA", "CAA", "CNAME", "DNAME", "DNSKEY", "DS", "HTTPS", "MX", "NAPTR",
	"NS", "PTR", "RP", "RRSIG", "SRV", "SSHFP", "SVCB", "TLSA", "TXT",
}

// recordResourceModel describes the resource data model.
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
		MarkdownDescription: "Static records in a BIND primary zone. Requires the `os-bind` plugin. OPNsense bumps the zone serial whenever a record changes.",
		Version:             1,

		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether to enable this record. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"domain": schema.StringAttribute{
				MarkdownDescription: "ID of the `opnsense_bind_domain` the record belongs to.",
				Required:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the record relative to the zone (e.g. `\"www\"`), or `\"@\"` for the zone apex. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "Record type. One of `A`, `AAAA`, `CAA`, `CNAME`, `DNAME`, `DNSKEY`, `DS`, `HTTPS`, `MX`, `NAPTR`, `NS`, `PTR`, `RP`, `RRSIG`, `SRV`, `SSHFP`, `SVCB`, `TLSA`, `TXT`. Defaults to `\"A\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("A"),
				Validators: []validator.String{
					stringvalidator.OneOf(recordTypes...),
				},
			},
			"value": schema.StringAttribute{
				MarkdownDescription: "Value of the record, in zone file syntax (e.g. `\"192.168.1.10\"`, `\"10 mail.example.com.\"`).",
				Required:            true,
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the record.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func recordDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "Static records in a BIND zone. Requires the `os-bind` plugin.",

		Attributes: map[string]dschema.Attribute{
			"id": dschema.StringAttribute{
				MarkdownDescription: "UUID of the record.",
				Required:            true,
			},
			"enabled": dschema.BoolAttribute{
				MarkdownDescription: "Whether this record is enabled.",
				Computed:            true,
			},
			"domain": dschema.StringAttribute{
				MarkdownDescription: "ID of the BIND domain the record belongs to.",
				Computed:            true,
			},
			"name": dschema.StringAttribute{
				MarkdownDescription: "Name of the record relative to the zone.",
				Computed:            true,
			},
			"type": dschema.StringAttribute{
				MarkdownDescription: "Record type.",
				Computed:            true,
			},
			"value": dschema.StringAttribute{
				MarkdownDescription: "Value of the record.",
				Computed:            true,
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
		Domain:  types.StringValue(string(d.Domain)),
		Name:    types.StringValue(d.Name),
		Type:    types.StringValue(string(d.Type)),
		Value:   types.StringValue(d.Value),
	}, nil
}
