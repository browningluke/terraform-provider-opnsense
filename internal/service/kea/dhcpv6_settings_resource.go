package kea

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &dhcpv6SettingsResource{}
var _ resource.ResourceWithConfigure = &dhcpv6SettingsResource{}
var _ resource.ResourceWithImportState = &dhcpv6SettingsResource{}

func newDhcpv6SettingsResource() resource.Resource {
	return &dhcpv6SettingsResource{}
}

// dhcpv6SettingsResource is a SINGLETON resource: it manages existing upstream
// configuration that cannot be created or destroyed via Terraform.
type dhcpv6SettingsResource struct {
	client opnsense.Client
}

func (r *dhcpv6SettingsResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kea_dhcpv6_settings"
}

func (r *dhcpv6SettingsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = dhcpv6SettingsResourceSchema()
}

func (r *dhcpv6SettingsResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	apiClient, ok := req.ProviderData.(*api.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *api.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.client = opnsense.NewClient(apiClient)
}

// Create is blocked for singleton resources. Users must import the resource first.
func (r *dhcpv6SettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	resp.Diagnostics.AddError(
		"Cannot Create Singleton Resource",
		"This resource manages the existing Kea DHCPv6 server settings, which cannot be created or destroyed.\n\n"+
			"To manage this resource, import it first:\n"+
			"  terraform import opnsense_kea_dhcpv6_settings.<name> "+dhcpv6SettingsID+"\n\n"+
			"or use an import block with id = \""+dhcpv6SettingsID+"\".",
	)
}

func (r *dhcpv6SettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *dhcpv6SettingsResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	settings, err := r.client.Kea().SettingsDHCPv6Get(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read kea dhcpv6 settings, got error: %s", err))
		return
	}

	model := convertDhcpv6SettingsStructToSchema(&settings.DHCPv6)

	tflog.Trace(ctx, "read kea dhcpv6 settings resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *dhcpv6SettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *dhcpv6SettingsResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	current, err := r.client.Kea().SettingsDHCPv6Get(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read kea dhcpv6 settings, got error: %s", err))
		return
	}
	settings := current.DHCPv6
	applyDhcpv6SettingsToStruct(data, &settings)

	result, err := r.client.Kea().SettingsDHCPv6Update(ctx, &settings)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to update kea dhcpv6 settings, got error: %s", err))
		return
	}
	if result.Result != "saved" {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to update kea dhcpv6 settings, got result: %q", result.Result))
		return
	}

	if _, err = r.client.Kea().SettingsReconfigure(ctx); err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to reconfigure kea service, got error: %s", err))
		return
	}

	updated, err := r.client.Kea().SettingsDHCPv6Get(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read updated kea dhcpv6 settings, got error: %s", err))
		return
	}

	model := convertDhcpv6SettingsStructToSchema(&updated.DHCPv6)

	tflog.Trace(ctx, "updated kea dhcpv6 settings resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// Delete only removes the resource from state; upstream settings are untouched.
func (r *dhcpv6SettingsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.AddWarning(
		"Singleton Resource Removed From State Only",
		"This resource has been removed from Terraform state, but the Kea DHCPv6 "+
			"configuration has NOT been deleted or modified.\n\n"+
			"To manage it again, re-import it with the ID \""+dhcpv6SettingsID+"\".",
	)
}

// ImportState imports the singleton using the fixed ID.
func (r *dhcpv6SettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID != dhcpv6SettingsID {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			fmt.Sprintf("This is a singleton resource and must be imported using the ID %q.\n\n"+
				"Usage:\n"+
				"  terraform import opnsense_kea_dhcpv6_settings.<name> %s\n\n"+
				"You provided: %q", dhcpv6SettingsID, dhcpv6SettingsID, req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}
