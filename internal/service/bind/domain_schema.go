package bind

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/bind"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// domainTypePrimary is the only zone type this resource manages; it is
// created through /bind/domain/add_primary_domain.
const domainTypePrimary = "primary"

// domainResourceModel describes the resource data model.
type domainResourceModel struct {
	Enabled              types.Bool   `tfsdk:"enabled"`
	DomainName           types.String `tfsdk:"domain_name"`
	AllowTransfer        types.Set    `tfsdk:"allow_transfer"`
	AllowRndcTransfer    types.Bool   `tfsdk:"allow_rndc_transfer"`
	AllowQuery           types.Set    `tfsdk:"allow_query"`
	AllowRndcUpdate      types.Bool   `tfsdk:"allow_rndc_update"`
	AllowNotifySecondary types.Set    `tfsdk:"allow_notify_secondary"`
	TimeToLive           types.Int64  `tfsdk:"ttl"`
	Refresh              types.Int64  `tfsdk:"refresh"`
	Retry                types.Int64  `tfsdk:"retry"`
	Expire               types.Int64  `tfsdk:"expire"`
	Negative             types.Int64  `tfsdk:"negative"`
	MailAdmin            types.String `tfsdk:"mail_admin"`
	DnsServer            types.String `tfsdk:"dns_server"`

	Id types.String `tfsdk:"id"`
}

// domainDataSourceModel adds read-only attributes to the resource model.
type domainDataSourceModel struct {
	domainResourceModel
	Type   types.String `tfsdk:"type"`
	Serial types.String `tfsdk:"serial"`
}

func domainResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Primary zones served by the BIND DNS server. Requires the `os-bind` plugin. " +
			"Records in the zone are managed with `opnsense_bind_record`; dynamic updates (for example from Kea DDNS) are accepted when the zone allows them.",
		Version: 1,

		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether to enable this zone. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"domain_name": schema.StringAttribute{
				MarkdownDescription: "Name of the zone (e.g. `\"example.com\"` or `\"1.168.192.in-addr.arpa\"`).",
				Required:            true,
			},
			"allow_transfer": schema.SetAttribute{
				MarkdownDescription: "Set of `opnsense_bind_acl` IDs allowed to transfer this zone. Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"allow_rndc_transfer": schema.BoolAttribute{
				MarkdownDescription: "When enabled, zone transfers signed with the rndc key are allowed. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"allow_query": schema.SetAttribute{
				MarkdownDescription: "Set of `opnsense_bind_acl` IDs allowed to query this zone. Empty uses the global setting. Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"allow_rndc_update": schema.BoolAttribute{
				MarkdownDescription: "When enabled, dynamic updates signed with the rndc key (`rndc-key`) are accepted for this zone. Required for Kea DDNS updates that use that key. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"allow_notify_secondary": schema.SetAttribute{
				MarkdownDescription: "Set of secondary server IP addresses to send NOTIFY messages to. Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"ttl": schema.Int64Attribute{
				MarkdownDescription: "Default TTL of the zone in seconds (60 to 86400). Defaults to `86400`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(86400),
				Validators:          []validator.Int64{int64validator.Between(60, 86400)},
			},
			"refresh": schema.Int64Attribute{
				MarkdownDescription: "SOA refresh interval in seconds (60 to 86400). Defaults to `21600`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(21600),
				Validators:          []validator.Int64{int64validator.Between(60, 86400)},
			},
			"retry": schema.Int64Attribute{
				MarkdownDescription: "SOA retry interval in seconds (60 to 86400). Defaults to `3600`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(3600),
				Validators:          []validator.Int64{int64validator.Between(60, 86400)},
			},
			"expire": schema.Int64Attribute{
				MarkdownDescription: "SOA expire time in seconds (60 to 10000000). Defaults to `3542400`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(3542400),
				Validators:          []validator.Int64{int64validator.Between(60, 10000000)},
			},
			"negative": schema.Int64Attribute{
				MarkdownDescription: "SOA negative caching TTL in seconds (60 to 86400). Defaults to `3600`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(3600),
				Validators:          []validator.Int64{int64validator.Between(60, 86400)},
			},
			"mail_admin": schema.StringAttribute{
				MarkdownDescription: "Mail address of the zone administrator, in SOA notation. Defaults to `\"mail.opnsense.localdomain\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("mail.opnsense.localdomain"),
			},
			"dns_server": schema.StringAttribute{
				MarkdownDescription: "Hostname of the primary name server of the zone (SOA MNAME and NS record). Defaults to `\"opnsense.localdomain\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("opnsense.localdomain"),
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the zone.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func domainDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "Zones served by the BIND DNS server. Requires the `os-bind` plugin.",

		Attributes: map[string]dschema.Attribute{
			"id": dschema.StringAttribute{
				MarkdownDescription: "UUID of the zone.",
				Required:            true,
			},
			"type": dschema.StringAttribute{
				MarkdownDescription: "Type of the zone (`primary`, `secondary` or `forward`).",
				Computed:            true,
			},
			"serial": dschema.StringAttribute{
				MarkdownDescription: "Current SOA serial of the zone.",
				Computed:            true,
			},
			"enabled": dschema.BoolAttribute{
				MarkdownDescription: "Whether this zone is enabled.",
				Computed:            true,
			},
			"domain_name": dschema.StringAttribute{
				MarkdownDescription: "Name of the zone.",
				Computed:            true,
			},
			"allow_transfer": dschema.SetAttribute{
				MarkdownDescription: "Set of ACL IDs allowed to transfer this zone.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"allow_rndc_transfer": dschema.BoolAttribute{
				MarkdownDescription: "Whether zone transfers signed with the rndc key are allowed.",
				Computed:            true,
			},
			"allow_query": dschema.SetAttribute{
				MarkdownDescription: "Set of ACL IDs allowed to query this zone.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"allow_rndc_update": dschema.BoolAttribute{
				MarkdownDescription: "Whether dynamic updates signed with the rndc key are accepted.",
				Computed:            true,
			},
			"allow_notify_secondary": dschema.SetAttribute{
				MarkdownDescription: "Set of secondary server IP addresses that receive NOTIFY messages.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"ttl": dschema.Int64Attribute{
				MarkdownDescription: "Default TTL of the zone in seconds.",
				Computed:            true,
			},
			"refresh": dschema.Int64Attribute{
				MarkdownDescription: "SOA refresh interval in seconds.",
				Computed:            true,
			},
			"retry": dschema.Int64Attribute{
				MarkdownDescription: "SOA retry interval in seconds.",
				Computed:            true,
			},
			"expire": dschema.Int64Attribute{
				MarkdownDescription: "SOA expire time in seconds.",
				Computed:            true,
			},
			"negative": dschema.Int64Attribute{
				MarkdownDescription: "SOA negative caching TTL in seconds.",
				Computed:            true,
			},
			"mail_admin": dschema.StringAttribute{
				MarkdownDescription: "Mail address of the zone administrator, in SOA notation.",
				Computed:            true,
			},
			"dns_server": dschema.StringAttribute{
				MarkdownDescription: "Hostname of the primary name server of the zone.",
				Computed:            true,
			},
		},
	}
}

// convertDomainSchemaToStruct builds the API struct. The SOA serial is
// maintained by OPNsense (bumped on every record change), so callers that
// update an existing zone must carry the current serial over.
func convertDomainSchemaToStruct(d *domainResourceModel) (*bind.PrimaryDomain, error) {
	return &bind.PrimaryDomain{
		DomainName:           d.DomainName.ValueString(),
		Enabled:              tools.BoolToString(d.Enabled.ValueBool()),
		Type:                 api.SelectedMap(domainTypePrimary),
		AllowTransfer:        api.SelectedMapList(tools.SetToStringSlice(d.AllowTransfer)),
		AllowQuery:           api.SelectedMapList(tools.SetToStringSlice(d.AllowQuery)),
		AllowRndcTransfer:    tools.BoolToString(d.AllowRndcTransfer.ValueBool()),
		AllowRndcUpdate:      tools.BoolToString(d.AllowRndcUpdate.ValueBool()),
		AllowNotifySecondary: api.SelectedMapList(tools.SetToStringSlice(d.AllowNotifySecondary)),
		TimeToLive:           tools.Int64ToStringNegative(d.TimeToLive.ValueInt64()),
		Refresh:              tools.Int64ToStringNegative(d.Refresh.ValueInt64()),
		Retry:                tools.Int64ToStringNegative(d.Retry.ValueInt64()),
		Expire:               tools.Int64ToStringNegative(d.Expire.ValueInt64()),
		Negative:             tools.Int64ToStringNegative(d.Negative.ValueInt64()),
		MailAdmin:            d.MailAdmin.ValueString(),
		DnsServer:            d.DnsServer.ValueString(),
	}, nil
}

func convertDomainStructToSchema(d *bind.PrimaryDomain) (*domainResourceModel, error) {
	return &domainResourceModel{
		Enabled:              types.BoolValue(tools.StringToBool(d.Enabled)),
		DomainName:           types.StringValue(d.DomainName),
		AllowTransfer:        tools.StringSliceToSet(d.AllowTransfer),
		AllowRndcTransfer:    types.BoolValue(tools.StringToBool(d.AllowRndcTransfer)),
		AllowQuery:           tools.StringSliceToSet(d.AllowQuery),
		AllowRndcUpdate:      types.BoolValue(tools.StringToBool(d.AllowRndcUpdate)),
		AllowNotifySecondary: tools.StringSliceToSet(d.AllowNotifySecondary),
		TimeToLive:           types.Int64Value(tools.StringToInt64(d.TimeToLive)),
		Refresh:              types.Int64Value(tools.StringToInt64(d.Refresh)),
		Retry:                types.Int64Value(tools.StringToInt64(d.Retry)),
		Expire:               types.Int64Value(tools.StringToInt64(d.Expire)),
		Negative:             types.Int64Value(tools.StringToInt64(d.Negative)),
		MailAdmin:            types.StringValue(d.MailAdmin),
		DnsServer:            types.StringValue(d.DnsServer),
	}, nil
}
