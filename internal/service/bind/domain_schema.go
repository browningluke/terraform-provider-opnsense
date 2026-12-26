package bind

import (
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/bind"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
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

type domainResourceModel struct {
	Enabled           types.Bool   `tfsdk:"enabled"`
	DomainName        types.String `tfsdk:"domain_name"`
	AllowTransfer     types.Set    `tfsdk:"allow_transfer"`
	AllowRndcTransfer types.Bool   `tfsdk:"allow_rndc_transfer"`
	AllowQuery        types.Set    `tfsdk:"allow_query"`
	AllowRndcUpdate   types.Bool   `tfsdk:"allow_rndc_update"`
	TimeToLive        types.Int64  `tfsdk:"ttl"`
	Refresh           types.Int64  `tfsdk:"refresh"`
	Retry             types.Int64  `tfsdk:"retry"`
	Expire            types.Int64  `tfsdk:"expire"`
	Negative          types.Int64  `tfsdk:"negative"`
	MailAdmin         types.String `tfsdk:"mail_admin"`
	DnsServer         types.String `tfsdk:"dns_server"`

	Id types.String `tfsdk:"id"`
}

func domainInt(desc string, def, min, max int64) schema.Int64Attribute {
	return schema.Int64Attribute{
		MarkdownDescription: fmt.Sprintf("%s Must be between %d and %d. Defaults to `%d`.", desc, min, max, def),
		Optional:            true,
		Computed:            true,
		Default:             int64default.StaticInt64(def),
		Validators:          []validator.Int64{int64validator.Between(min, max)},
	}
}

func domainResourceSchema() schema.Schema {
	emptySet := setdefault.StaticValue(tools.EmptySetValue(types.StringType))
	return schema.Schema{
		MarkdownDescription: "A BIND primary zone (Services > BIND > Configuration > Primary Zones). Requires the `os-bind` plugin. " +
			"Secondary and forward zones are not supported: reading one fails instead of turning it into a primary zone.",
		Version: 1,
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether to enable this zone. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"domain_name": schema.StringAttribute{
				MarkdownDescription: "Set the name for this zone. Both forward and reverse zones may be specified, i.e. `example.com` or `0.168.192.in-addr.arpa`.",
				Required:            true,
			},
			"allow_transfer": schema.SetAttribute{
				MarkdownDescription: "IDs of the `opnsense_bind_acl` resources whose servers may retrieve this zone. Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             emptySet,
			},
			"allow_rndc_transfer": schema.BoolAttribute{
				MarkdownDescription: "When enabled, transfers signed with the RNDC key named `rndc-key` are allowed. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"allow_query": schema.SetAttribute{
				MarkdownDescription: "IDs of the `opnsense_bind_acl` resources whose clients may query this zone. Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             emptySet,
			},
			"allow_rndc_update": schema.BoolAttribute{
				MarkdownDescription: "When enabled, updates signed with the RNDC key named `rndc-key` are allowed (for example from Kea DDNS). Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"ttl":      domainInt("Set the general Time To Live for this zone, in seconds.", 86400, 60, 86400),
			"refresh":  domainInt("Set the time in seconds after which name servers should refresh the zone information.", 21600, 60, 86400),
			"retry":    domainInt("Set the time in seconds after which name servers should retry requests if the primary does not respond.", 3600, 60, 86400),
			"expire":   domainInt("Set the time in seconds after which name servers should stop answering requests if the primary does not respond.", 3542400, 60, 10000000),
			"negative": domainInt("Set the time in seconds after which an entry for a non-existent record should expire from cache.", 3600, 60, 86400),
			"mail_admin": schema.StringAttribute{
				MarkdownDescription: "Set the mail address of the zone admin. An `@` is replaced with a dot in the zone data. Defaults to `\"mail.opnsense.localdomain\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("mail.opnsense.localdomain"),
			},
			"dns_server": schema.StringAttribute{
				MarkdownDescription: "Set the DNS server hosting this file. This should usually be the FQDN of the firewall where the BIND plugin is installed. Defaults to `\"opnsense.localdomain\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("opnsense.localdomain"),
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the zone.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

// requirePrimary refuses secondary and forward zones, which share the domain
// endpoints and would otherwise import as if they were primary zones.
func requirePrimary(d *bind.PrimaryDomain) error {
	if t := d.Type.String(); t != "" && t != "primary" {
		return fmt.Errorf("zone %q is a %s zone; opnsense_bind_domain only manages primary zones", d.DomainName, t)
	}
	return nil
}

func convertDomainSchemaToStruct(d *domainResourceModel) (*bind.PrimaryDomain, error) {
	return &bind.PrimaryDomain{
		DomainName:        d.DomainName.ValueString(),
		Enabled:           tools.BoolToString(d.Enabled.ValueBool()),
		AllowTransfer:     api.SelectedMapList(tools.SetToStringSlice(d.AllowTransfer)),
		AllowRndcTransfer: tools.BoolToString(d.AllowRndcTransfer.ValueBool()),
		AllowQuery:        api.SelectedMapList(tools.SetToStringSlice(d.AllowQuery)),
		AllowRndcUpdate:   tools.BoolToString(d.AllowRndcUpdate.ValueBool()),
		TimeToLive:        tools.Int64ToString(d.TimeToLive.ValueInt64()),
		Refresh:           tools.Int64ToString(d.Refresh.ValueInt64()),
		Retry:             tools.Int64ToString(d.Retry.ValueInt64()),
		Expire:            tools.Int64ToString(d.Expire.ValueInt64()),
		Negative:          tools.Int64ToString(d.Negative.ValueInt64()),
		MailAdmin:         d.MailAdmin.ValueString(),
		DnsServer:         d.DnsServer.ValueString(),
	}, nil
}

func convertDomainStructToSchema(d *bind.PrimaryDomain) (*domainResourceModel, error) {
	return &domainResourceModel{
		Enabled:           types.BoolValue(tools.StringToBool(d.Enabled)),
		DomainName:        types.StringValue(d.DomainName),
		AllowTransfer:     tools.StringSliceToSet(d.AllowTransfer),
		AllowRndcTransfer: types.BoolValue(tools.StringToBool(d.AllowRndcTransfer)),
		AllowQuery:        tools.StringSliceToSet(d.AllowQuery),
		AllowRndcUpdate:   types.BoolValue(tools.StringToBool(d.AllowRndcUpdate)),
		TimeToLive:        types.Int64Value(tools.StringToInt64(d.TimeToLive)),
		Refresh:           types.Int64Value(tools.StringToInt64(d.Refresh)),
		Retry:             types.Int64Value(tools.StringToInt64(d.Retry)),
		Expire:            types.Int64Value(tools.StringToInt64(d.Expire)),
		Negative:          types.Int64Value(tools.StringToInt64(d.Negative)),
		MailAdmin:         types.StringValue(d.MailAdmin),
		DnsServer:         types.StringValue(d.DnsServer),
	}, nil
}
