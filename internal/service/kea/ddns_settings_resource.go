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
var _ resource.Resource = &ddnsSettingsResource{}
var _ resource.ResourceWithConfigure = &ddnsSettingsResource{}
var _ resource.ResourceWithImportState = &ddnsSettingsResource{}

func newDdnsSettingsResource() resource.Resource {
	return &ddnsSettingsResource{}
}

// ddnsSettingsResource is a SINGLETON resource: it manages existing upstream
// configuration that cannot be created or destroyed via Terraform.
type ddnsSettingsResource struct {
	client opnsense.Client
}

func (r *ddnsSettingsResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kea_ddns_settings"
}

func (r *ddnsSettingsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ddnsSettingsResourceSchema()
}

func (r *ddnsSettingsResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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
func (r *ddnsSettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	resp.Diagnostics.AddError(
		"Cannot Create Singleton Resource",
		"This resource manages the existing Kea DHCP-DDNS configuration, which cannot be created or destroyed.\n\n"+
			"To manage this resource, import it first:\n"+
			"  terraform import opnsense_kea_ddns_settings.<name> "+ddnsSettingsID+"\n\n"+
			"or use an import block with id = \""+ddnsSettingsID+"\".",
	)
}

func (r *ddnsSettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *ddnsSettingsResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	settings, err := r.client.Kea().SettingsDdnsGet(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read kea ddns settings, got error: %s", err))
		return
	}

	model := convertDdnsSettingsStructToSchema(&settings.Ddns)

	tflog.Trace(ctx, "read kea ddns settings resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *ddnsSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *ddnsSettingsResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := r.client.Kea().SettingsDdnsUpdate(ctx, convertDdnsSettingsSchemaToStruct(data))
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to update kea ddns settings, got error: %s", err))
		return
	}
	if result.Result != "saved" {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to update kea ddns settings, got result: %q", result.Result))
		return
	}

	if _, err = r.client.Kea().SettingsReconfigure(ctx); err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to reconfigure kea service, got error: %s", err))
		return
	}

	settings, err := r.client.Kea().SettingsDdnsGet(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read updated kea ddns settings, got error: %s", err))
		return
	}

	model := convertDdnsSettingsStructToSchema(&settings.Ddns)

	tflog.Trace(ctx, "updated kea ddns settings resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// Delete only removes the resource from state; upstream settings are untouched.
func (r *ddnsSettingsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.AddWarning(
		"Singleton Resource Removed From State Only",
		"This resource has been removed from Terraform state, but the Kea DHCP-DDNS "+
			"configuration has NOT been deleted or modified.\n\n"+
			"To manage it again, re-import it with the ID \""+ddnsSettingsID+"\".",
	)
}

// ImportState imports the singleton using the fixed ID.
func (r *ddnsSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID != ddnsSettingsID {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			fmt.Sprintf("This is a singleton resource and must be imported using the ID %q.\n\n"+
				"Usage:\n"+
				"  terraform import opnsense_kea_ddns_settings.<name> %s\n\n"+
				"You provided: %q", ddnsSettingsID, ddnsSettingsID, req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}
