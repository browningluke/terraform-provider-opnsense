package generic

import (
	"context"
	"errors"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/errs"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

type GenericSingletonResource[OpnSenseType any, TerraformSchema any] struct {
	Definition       Definition[OpnSenseType, TerraformSchema]
	Client           opnsense.Client
	ProviderTypeName string
}

func (r *GenericSingletonResource[OpnSenseType, TerraformSchema]) buildId() string {
	return r.Definition.GetID(nil).ValueString()
}

func (r *GenericSingletonResource[OpnSenseType, TerraformSchema]) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	r.ProviderTypeName = req.ProviderTypeName

	resp.TypeName = buildTerraformTypeName(req.ProviderTypeName, r.Definition)
}

func (r *GenericSingletonResource[OpnSenseType, TerraformSchema]) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = r.Definition.ResourceSchema
}

func (r *GenericSingletonResource[OpnSenseType, TerraformSchema]) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	client, err := configureClient(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", err.Error())
		return
	}

	r.Client = client
}

func (r *GenericSingletonResource[OpnSenseType, TerraformSchema]) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	typeName := buildTerraformTypeName(r.ProviderTypeName, r.Definition)
	resp.Diagnostics.AddError("Import Required", fmt.Sprintf(
		"%s is a singleton that always exists on the firewall. Import it before managing it:\n\n"+
			"  import {\n    to = %s.<name>\n    id = %q\n  }",
		typeName, typeName, r.buildId()))
}

func (r *GenericSingletonResource[OpnSenseType, TerraformSchema]) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *TerraformSchema

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	model, err := readBack(ctx, r.Client, r.Definition, data)
	if err != nil {
		var notFoundError *errs.NotFoundError

		if errors.As(err, &notFoundError) {
			tflog.Warn(
				ctx,
				fmt.Sprintf("%s %s not present in remote, removing from state", r.Definition.ServiceName, r.Definition.TypeName),
			)
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError("Client Error", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *GenericSingletonResource[OpnSenseType, TerraformSchema]) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if r.Definition.Update == nil {
		resp.Diagnostics.AddError("Invalid Resource Definition",
			fmt.Sprintf("Update operation is not defined for '%s %s'.", r.Definition.ServiceName, r.Definition.TypeName),
		)
		return
	}

	var data *TerraformSchema

	// 1. Diagnostic
	plan, diags := planWithWriteOnly(ctx, r.Definition.ResourceSchema, req.Plan, req.Config)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// 2. Convert
	resourceStruct, err := r.Definition.FromModel(data)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to parse '%s' from '%s', got error: %s", r.Definition.TypeName, r.Definition.ServiceName, err))
		return
	}

	// 3. Update on Server
	err = r.Definition.Update(ctx, r.Client, r.buildId(), resourceStruct)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to update '%s' from '%s', got error: %s", r.Definition.TypeName, r.Definition.ServiceName, err))
		return
	}

	// Optional: 3.a Reconfigure
	if r.Definition.Reconfigure != nil {
		if err := r.Definition.Reconfigure(ctx, r.Client); err != nil {
			resp.Diagnostics.AddError("Client Error",
				fmt.Sprintf("Unable to reconfigure %s settings, got error: %s", r.Definition.ServiceName, err))
			return
		}
	}

	// 4. Load Settings again
	resourceModel, err := readBack(ctx, r.Client, r.Definition, data)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read '%s' from '%s', got error: %s", r.Definition.TypeName, r.Definition.ServiceName, err))
		return
	}

	tflog.Trace(ctx, fmt.Sprintf("updated %s settings resource", r.Definition.ServiceName))

	resp.Diagnostics.Append(resp.State.Set(ctx, &resourceModel)...)
}

func (r *GenericSingletonResource[OpnSenseType, TerraformSchema]) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *TerraformSchema

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Warn(ctx,
		fmt.Sprintf("Singleton resource removed from Terraform state. "+
			"The %s settings remain unchanged and will not be deleted.", r.Definition.ServiceName))

	resp.Diagnostics.AddWarning(
		"Singleton Resource Removed From State Only",
		fmt.Sprintf(
			"This resource has been removed from Terraform state, but the %s "+
				"settings have NOT been deleted or modified. They remain active "+
				"on the firewall.\n\n"+
				"To manage this resource again in the future, re-import it:\n"+
				"  terraform import %s.<name> %s",
			r.Definition.ServiceName,
			buildTerraformTypeName(r.ProviderTypeName, r.Definition),
			r.buildId(),
		),
	)
}

func (r *GenericSingletonResource[OpnSenseType, TerraformSchema]) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID != r.buildId() {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			fmt.Sprintf(
				"This is a singleton resource and must be imported using the ID '%s'.\n\n"+
					"Usage:\n"+
					"  terraform import %s.<name> %s\n\n"+
					"You provided: %q",
				r.buildId(),
				buildTerraformTypeName(r.ProviderTypeName, r.Definition),
				r.buildId(),
				req.ID,
			),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)

	tflog.Info(ctx, fmt.Sprintf("imported %s settings resource", r.Definition.ServiceName), map[string]any{"id": req.ID})
}

func (r *GenericSingletonResource[OpnSenseType, TerraformSchema]) ConfigValidators(ctx context.Context) []resource.ConfigValidator {
	if r.Definition.ConfigValidators == nil {
		return nil
	}
	return r.Definition.ConfigValidators(ctx)
}
