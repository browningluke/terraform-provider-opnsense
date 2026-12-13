package nodeexporter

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
var _ resource.Resource = &serviceSettingsResource{}
var _ resource.ResourceWithConfigure = &serviceSettingsResource{}
var _ resource.ResourceWithImportState = &serviceSettingsResource{}

func newServiceSettingsResource() resource.Resource {
	return &serviceSettingsResource{}
}

// serviceSettingsResource is a SINGLETON resource: it manages existing upstream
// configuration that cannot be created or destroyed via Terraform.
type serviceSettingsResource struct {
	client opnsense.Client
}

func (r *serviceSettingsResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_node_exporter_settings"
}

func (r *serviceSettingsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = serviceSettingsResourceSchema()
}

func (r *serviceSettingsResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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
func (r *serviceSettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	resp.Diagnostics.AddError(
		"Cannot Create Singleton Resource",
		"This resource manages the existing node exporter settings, which cannot be created or destroyed.\n\n"+
			"To manage this resource, import it first:\n"+
			"  terraform import opnsense_node_exporter_settings.<name> "+serviceSettingsID+"\n\n"+
			"or use an import block with id = \""+serviceSettingsID+"\".",
	)
}

func (r *serviceSettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *serviceSettingsResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	settings, err := r.client.Nodeexporter().GeneralGet(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read node exporter settings, got error: %s", err))
		return
	}

	model := convertServiceSettingsStructToSchema(&settings.General)

	tflog.Trace(ctx, "read node exporter settings resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *serviceSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *serviceSettingsResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Start from the stored settings so the unmanaged interrupts field is sent back unchanged.
	current, err := r.client.Nodeexporter().GeneralGet(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read node exporter settings, got error: %s", err))
		return
	}
	settings := convertServiceSettingsSchemaToStruct(data)
	settings.Interrupts = current.General.Interrupts

	result, err := r.client.Nodeexporter().GeneralUpdate(ctx, settings)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to update node exporter settings, got error: %s", err))
		return
	}
	if result.Result != "saved" {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to update node exporter settings, got result: %q", result.Result))
		return
	}

	if _, err = r.client.Nodeexporter().GeneralReconfigure(ctx); err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to reconfigure node exporter settings, got error: %s", err))
		return
	}

	updated, err := r.client.Nodeexporter().GeneralGet(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read updated node exporter settings, got error: %s", err))
		return
	}

	model := convertServiceSettingsStructToSchema(&updated.General)

	tflog.Trace(ctx, "updated node exporter settings resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// Delete only removes the resource from state; upstream settings are untouched.
func (r *serviceSettingsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.AddWarning(
		"Singleton Resource Removed From State Only",
		"This resource has been removed from Terraform state, but the node exporter settings "+
			"have NOT been deleted or modified.\n\n"+
			"To manage it again, re-import it with the ID \""+serviceSettingsID+"\".",
	)
}

// ImportState imports the singleton using the fixed ID.
func (r *serviceSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID != serviceSettingsID {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			fmt.Sprintf("This is a singleton resource and must be imported using the ID %q.\n\n"+
				"Usage:\n"+
				"  terraform import opnsense_node_exporter_settings.<name> %s\n\n"+
				"You provided: %q", serviceSettingsID, serviceSettingsID, req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}
