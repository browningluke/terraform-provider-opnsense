package firewall

import (
	"context"
	"fmt"
	"strings"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &sourceNatSettingsResource{}
var _ resource.ResourceWithConfigure = &sourceNatSettingsResource{}
var _ resource.ResourceWithImportState = &sourceNatSettingsResource{}

func newSourceNatSettingsResource() resource.Resource {
	return &sourceNatSettingsResource{}
}

// sourceNatSettingsResource is a SINGLETON resource: it manages existing upstream
// configuration that cannot be created or destroyed via Terraform.
type sourceNatSettingsResource struct {
	client opnsense.Client
}

func (r *sourceNatSettingsResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_firewall_source_nat_settings"
}

func (r *sourceNatSettingsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = sourceNatSettingsResourceSchema()
}

func (r *sourceNatSettingsResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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
func (r *sourceNatSettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	resp.Diagnostics.AddError(
		"Cannot Create Singleton Resource",
		"This resource manages the existing source NAT mode, which cannot be created or destroyed.\n\n"+
			"To manage this resource, import it first:\n"+
			"  terraform import opnsense_firewall_source_nat_settings.<name> "+sourceNatSettingsID+"\n\n"+
			"or use an import block with id = \""+sourceNatSettingsID+"\".",
	)
}

func (r *sourceNatSettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *sourceNatSettingsResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	settings, err := r.client.Firewall().SourceNatGet(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read firewall source nat settings, got error: %s", err))
		return
	}

	model := convertSourceNatSettingsStructToSchema(&settings.Filter)

	tflog.Trace(ctx, "read firewall source nat settings resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *sourceNatSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *sourceNatSettingsResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := r.client.Firewall().SourceNatUpdate(ctx, convertSourceNatSettingsSchemaToStruct(data))
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to update firewall source nat settings, got error: %s", err))
		return
	}
	if result.Result != "saved" {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to update firewall source nat settings, got result: %q", result.Result))
		return
	}

	applied, err := r.client.Firewall().SourceNatApply(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to apply firewall source nat settings, got error: %s", err))
		return
	}
	if status := strings.ToLower(strings.TrimSpace(applied.Status)); status != "ok" {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to apply firewall source nat settings, got status: %q", applied.Status))
		return
	}

	settings, err := r.client.Firewall().SourceNatGet(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read updated firewall source nat settings, got error: %s", err))
		return
	}

	model := convertSourceNatSettingsStructToSchema(&settings.Filter)

	tflog.Trace(ctx, "updated firewall source nat settings resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// Delete only removes the resource from state; upstream settings are untouched.
func (r *sourceNatSettingsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.AddWarning(
		"Singleton Resource Removed From State Only",
		"This resource has been removed from Terraform state, but the source NAT mode "+
			"has NOT been modified.\n\n"+
			"To manage it again, re-import it with the ID \""+sourceNatSettingsID+"\".",
	)
}

// ImportState imports the singleton using the fixed ID.
func (r *sourceNatSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID != sourceNatSettingsID {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			fmt.Sprintf("This is a singleton resource and must be imported using the ID %q.\n\n"+
				"Usage:\n"+
				"  terraform import opnsense_firewall_source_nat_settings.<name> %s\n\n"+
				"You provided: %q", sourceNatSettingsID, sourceNatSettingsID, req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}
