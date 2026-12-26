package kea

import (
	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

// OPNsense only offers the IANA-assigned DHCPv6 codes and rejects the rest
// itself, so this checks only the 16-bit range.
func dhcpv6OptionResourceSchema() schema.Schema {
	return keaOptionResourceSchema("DHCPv6", int64validator.Between(0, 65535))
}

func convertDhcpv6OptionSchemaToStruct(d *keaOptionResourceModel) (*kea.OptionV6, error) {
	o := kea.OptionV6(*convertKeaOptionSchemaToStruct(d))
	return &o, nil
}

func convertDhcpv6OptionStructToSchema(d *kea.OptionV6) (*keaOptionResourceModel, error) {
	o := kea.OptionV4(*d)
	return convertKeaOptionStructToSchema(&o), nil
}
