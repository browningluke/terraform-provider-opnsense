package kea

import (
	"context"
	"errors"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/errs"
	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &dhcpv6SubnetResource{}
var _ resource.ResourceWithConfigure = &dhcpv6SubnetResource{}
var _ resource.ResourceWithImportState = &dhcpv6SubnetResource{}

func newDhcpv6SubnetResource() resource.Resource {
	return &dhcpv6SubnetResource{}
}

// dhcpv6SubnetResource defines the resource implementation.
type dhcpv6SubnetResource struct {
	client opnsense.Client
}

func (r *dhcpv6SubnetResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kea_dhcpv6_subnet"
}

func (r *dhcpv6SubnetResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = dhcpv6SubnetResourceSchema()
}

func (r *dhcpv6SubnetResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	apiClient, ok := req.ProviderData.(*api.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *opnsense.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.client = opnsense.NewClient(apiClient)
}

func (r *dhcpv6SubnetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *dhcpv6SubnetResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	subnet, err := convertDhcpv6SubnetSchemaToStruct(&data.dhcpv6SubnetModel)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to parse subnet, got error: %s", err))
		return
	}
	secret, diags := subnetDdnsSecret(ctx, req.Config, &data.subnetDdnsSecretModel, nil, "")
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	subnet.DdnsDomainKeySecret = secret

	id, err := r.client.Kea().AddSubnetV6(ctx, subnet)
	if err != nil {
		if id != "" {
			// The subnet was created but reconfigure failed; keep it in
			// state (read back when possible) so it is not orphaned.
			resp.Diagnostics.Append(r.setStateFromRemote(ctx, &resp.State, id, data)...)
		}

		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to create subnet, got error: %s", err))
		return
	}

	tflog.Trace(ctx, "created a resource")
	// Read back so state captures the assigned subnet_id and API-normalised values.
	resp.Diagnostics.Append(r.setStateFromRemote(ctx, &resp.State, id, data)...)
}

// setStateFromRemote reads the subnet back and stores it in state, keeping
// the write-only version from the plan. When the read fails, the planned
// values are stored instead.
func (r *dhcpv6SubnetResource) setStateFromRemote(ctx context.Context, state interface {
	Set(context.Context, interface{}) diag.Diagnostics
}, id string, planned *dhcpv6SubnetResourceModel) diag.Diagnostics {
	model := *planned
	model.Id = types.StringValue(id)
	if remote, err := r.client.Kea().GetSubnetV6(ctx, id); err == nil {
		if converted, convErr := convertDhcpv6SubnetStructToSchema(remote); convErr == nil {
			model.dhcpv6SubnetModel = *converted
			model.Id = types.StringValue(id)
		}
	}
	if model.SubnetId.IsUnknown() {
		model.SubnetId = types.Int64Null()
	}
	model.DdnsDomainKeySecretWo = types.StringNull()
	return state.Set(ctx, &model)
}

func (r *dhcpv6SubnetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *dhcpv6SubnetResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	subnet, err := r.client.Kea().GetSubnetV6(ctx, data.Id.ValueString())
	if err != nil {
		var notFoundError *errs.NotFoundError
		if errors.As(err, &notFoundError) {
			tflog.Warn(ctx, "subnet not present in remote, removing from state")
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read subnet, got error: %s", err))
		return
	}

	resModel, err := convertDhcpv6SubnetStructToSchema(subnet)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read subnet, got error: %s", err))
		return
	}

	model := dhcpv6SubnetResourceModel{dhcpv6SubnetModel: *resModel}
	model.Id = data.Id
	// The secret is never read back; its version only exists in Terraform.
	model.DdnsDomainKeySecretWo = types.StringNull()
	model.DdnsDomainKeySecretWoVersion = data.DdnsDomainKeySecretWoVersion
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *dhcpv6SubnetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state *dhcpv6SubnetResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	res, err := convertDhcpv6SubnetSchemaToStruct(&plan.dhcpv6SubnetModel)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to parse subnet, got error: %s", err))
		return
	}

	// The TSIG secret is a plain Base64 field: keep the stored one unless
	// the write-only version changed.
	current, err := r.client.Kea().GetSubnetV6(ctx, plan.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read subnet before update, got error: %s", err))
		return
	}
	secret, diags := subnetDdnsSecret(ctx, req.Config, &plan.subnetDdnsSecretModel, &state.subnetDdnsSecretModel, current.DdnsDomainKeySecret)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	res.DdnsDomainKeySecret = secret
	keepSubnetV6Identity(res, current)

	err = r.client.Kea().UpdateSubnetV6(ctx, plan.Id.ValueString(), res)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to update subnet, got error: %s", err))
		return
	}

	resp.Diagnostics.Append(r.setStateFromRemote(ctx, &resp.State, plan.Id.ValueString(), plan)...)
}

// keepSubnetV6Identity keeps the current subnet_id when none is planned, so
// an update never renumbers the subnet (and its leases).
func keepSubnetV6Identity(dst, current *kea.SubnetV6) {
	if dst.SubnetId == "" {
		dst.SubnetId = current.SubnetId
	}
}

func (r *dhcpv6SubnetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *dhcpv6SubnetResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.Kea().DeleteSubnetV6(ctx, data.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to delete subnet, got error: %s", err))
		return
	}
}

func (r *dhcpv6SubnetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
