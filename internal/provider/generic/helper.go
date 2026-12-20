package generic

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
)

// planWithWriteOnly returns plan with the values of top-level write-only
// attributes copied from config. Terraform keeps write-only values out of the
// plan and state, so config is the only place Create and Update can see them.
// The framework nulls them again in the state they save.
func planWithWriteOnly(ctx context.Context, s schema.Schema, plan tfsdk.Plan, config tfsdk.Config) (tfsdk.Plan, diag.Diagnostics) {
	var diags diag.Diagnostics
	for name, a := range s.Attributes {
		if !a.IsWriteOnly() {
			continue
		}
		var v attr.Value
		diags.Append(config.GetAttribute(ctx, path.Root(name), &v)...)
		diags.Append(plan.SetAttribute(ctx, path.Root(name), v)...)
	}
	return plan, diags
}

// buildTerraformTypeName returns <provider>_<service>_<type>, or
// <provider>_<service> when TypeName is empty (opnsense_route).
func buildTerraformTypeName[OpnSenseType any, TerraformSchema any](providerTypeName string, definition Definition[OpnSenseType, TerraformSchema]) string {
	if definition.TypeName == "" {
		return providerTypeName + "_" + definition.ServiceName
	}
	return fmt.Sprintf("%s_%s_%s", providerTypeName, definition.ServiceName, definition.TypeName)
}

func configureClient(providerData any) (opnsense.Client, error) {
	// Prevent panic if the provider has not been configured.
	if providerData == nil {
		return nil, nil
	}

	apiClient, ok := providerData.(*api.Client)
	if !ok {
		return nil, fmt.Errorf("expected *api.Client, got %T", providerData)
	}

	return opnsense.NewClient(apiClient), nil
}

func readResource[
	OpnSenseType any,
	TerraformSchema any,
](
	ctx context.Context,
	client opnsense.Client,
	definition Definition[OpnSenseType, TerraformSchema],
	data *TerraformSchema,
) (*TerraformSchema, error) {
	if definition.Read == nil {
		return nil, fmt.Errorf("Read operation is not defined for '%s_%s'", definition.ServiceName, definition.TypeName)
	}

	resourceStruct, err := definition.Read(ctx, client, definition.GetID(data).ValueString())
	if err != nil {
		return nil, err
	}

	model, err := definition.ToModel(resourceStruct)
	if err != nil {
		return nil, err
	}

	definition.SetID(model, definition.GetID(data))

	if definition.ReadHook != nil {
		if err := definition.ReadHook(ctx, client, model); err != nil {
			return nil, err
		}
	}

	return model, nil
}

// readBack reads the object so state holds what OPNsense stored (defaults,
// normalised values), then lets MergeWriteOnly restore values the API never
// returns from prior (the plan after a write, the state on refresh).
func readBack[OpnSenseType any, TerraformSchema any](
	ctx context.Context,
	client opnsense.Client,
	definition Definition[OpnSenseType, TerraformSchema],
	prior *TerraformSchema,
) (*TerraformSchema, error) {
	model, err := readResource(ctx, client, definition, prior)
	if err != nil {
		return nil, err
	}
	if definition.MergeWriteOnly != nil {
		definition.MergeWriteOnly(prior, model)
	}
	return model, nil
}
