package dyndns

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
var _ resource.Resource = &settingsResource{}
var _ resource.ResourceWithConfigure = &settingsResource{}
var _ resource.ResourceWithImportState = &settingsResource{}

func newSettingsResource() resource.Resource {
	return &settingsResource{}
}

// settingsResource is a SINGLETON resource: it manages existing upstream
// configuration that cannot be created or destroyed via Terraform.
type settingsResource struct {
	client opnsense.Client
}

func (r *settingsResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dyndns_settings"
}

func (r *settingsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = dyndnsSettingsResourceSchema()
}

func (r *settingsResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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
func (r *settingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	resp.Diagnostics.AddError(
		"Cannot Create Singleton Resource",
		"This resource manages the existing Dynamic DNS settings, which cannot be created or destroyed.\n\n"+
			"To manage this resource, import it first:\n"+
			"  terraform import opnsense_dyndns_settings.<name> "+dyndnsSettingsID+"\n\n"+
			"or use an import block with id = \""+dyndnsSettingsID+"\".",
	)
}

func (r *settingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *dyndnsSettingsResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	settings, err := r.client.Dyndns().SettingsGet(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read dyndns settings, got error: %s", err))
		return
	}

	model := convertDyndnsSettingsStructToSchema(&settings.Ddclient)

	tflog.Trace(ctx, "read dyndns settings resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *settingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *dyndnsSettingsResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := r.client.Dyndns().SettingsUpdate(ctx, convertDyndnsSettingsSchemaToStruct(data))
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to update dyndns settings, got error: %s", err))
		return
	}
	if result.Result != "saved" {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to update dyndns settings, got result: %q", result.Result))
		return
	}

	if _, err = r.client.Dyndns().ServiceReconfigure(ctx); err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to reconfigure dyndns service, got error: %s", err))
		return
	}

	settings, err := r.client.Dyndns().SettingsGet(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read updated dyndns settings, got error: %s", err))
		return
	}

	model := convertDyndnsSettingsStructToSchema(&settings.Ddclient)

	tflog.Trace(ctx, "updated dyndns settings resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// Delete only removes the resource from state; upstream settings are untouched.
func (r *settingsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.AddWarning(
		"Singleton Resource Removed From State Only",
		"This resource has been removed from Terraform state, but the Dynamic DNS settings "+
			"have NOT been deleted or modified.\n\n"+
			"To manage it again, re-import it with the ID \""+dyndnsSettingsID+"\".",
	)
}

// ImportState imports the singleton using the fixed ID.
func (r *settingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID != dyndnsSettingsID {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			fmt.Sprintf("This is a singleton resource and must be imported using the ID %q.\n\n"+
				"Usage:\n"+
				"  terraform import opnsense_dyndns_settings.<name> %s\n\n"+
				"You provided: %q", dyndnsSettingsID, dyndnsSettingsID, req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}
