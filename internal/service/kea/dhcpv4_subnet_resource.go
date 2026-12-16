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
var _ resource.Resource = &dhcpv4SubnetResource{}
var _ resource.ResourceWithConfigure = &dhcpv4SubnetResource{}
var _ resource.ResourceWithImportState = &dhcpv4SubnetResource{}
var _ resource.ResourceWithUpgradeState = &dhcpv4SubnetResource{}

func newDhcpv4SubnetResource() resource.Resource {
	return &dhcpv4SubnetResource{}
}

// dhcpv4SubnetResource defines the resource implementation.
type dhcpv4SubnetResource struct {
	client opnsense.Client
}

func (r *dhcpv4SubnetResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kea_dhcpv4_subnet"
}

func (r *dhcpv4SubnetResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = dhcpv4SubnetResourceSchema()
}

func (r *dhcpv4SubnetResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *dhcpv4SubnetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *dhcpv4SubnetResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	subnet, err := convertDhcpv4SubnetSchemaToStruct(&data.dhcpv4SubnetModel)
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

	id, err := r.client.Kea().AddSubnetV4(ctx, subnet)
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
func (r *dhcpv4SubnetResource) setStateFromRemote(ctx context.Context, state interface {
	Set(context.Context, interface{}) diag.Diagnostics
}, id string, planned *dhcpv4SubnetResourceModel) diag.Diagnostics {
	model := *planned
	model.Id = types.StringValue(id)
	if remote, err := r.client.Kea().GetSubnetV4(ctx, id); err == nil {
		if converted, convErr := convertDhcpv4SubnetStructToSchema(remote); convErr == nil {
			model.dhcpv4SubnetModel = *converted
			model.Id = types.StringValue(id)
		}
	}
	if model.SubnetId.IsUnknown() {
		model.SubnetId = types.Int64Null()
	}
	model.DdnsDomainKeySecretWo = types.StringNull()
	return state.Set(ctx, &model)
}

func (r *dhcpv4SubnetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *dhcpv4SubnetResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	subnet, err := r.client.Kea().GetSubnetV4(ctx, data.Id.ValueString())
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

	resModel, err := convertDhcpv4SubnetStructToSchema(subnet)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read subnet, got error: %s", err))
		return
	}

	model := dhcpv4SubnetResourceModel{dhcpv4SubnetModel: *resModel}
	model.Id = data.Id
	// The secret is never read back; its version only exists in Terraform.
	model.DdnsDomainKeySecretWo = types.StringNull()
	model.DdnsDomainKeySecretWoVersion = data.DdnsDomainKeySecretWoVersion
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *dhcpv4SubnetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state *dhcpv4SubnetResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	res, err := convertDhcpv4SubnetSchemaToStruct(&plan.dhcpv4SubnetModel)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to parse subnet, got error: %s", err))
		return
	}

	// The TSIG secret is a plain Base64 field: keep the stored one unless
	// the write-only version changed.
	current, err := r.client.Kea().GetSubnetV4(ctx, plan.Id.ValueString())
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
	keepSubnetV4Identity(res, current)

	err = r.client.Kea().UpdateSubnetV4(ctx, plan.Id.ValueString(), res)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to update subnet, got error: %s", err))
		return
	}

	resp.Diagnostics.Append(r.setStateFromRemote(ctx, &resp.State, plan.Id.ValueString(), plan)...)
}

// keepSubnetV4Identity keeps the current subnet_id when none is planned, so
// an update never renumbers the subnet (and its leases).
func keepSubnetV4Identity(dst, current *kea.SubnetV4) {
	if dst.SubnetId == "" {
		dst.SubnetId = current.SubnetId
	}
}

func (r *dhcpv4SubnetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *dhcpv4SubnetResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.Kea().DeleteSubnetV4(ctx, data.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to delete subnet, got error: %s", err))
		return
	}
}

func (r *dhcpv4SubnetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *dhcpv4SubnetResource) UpgradeState(ctx context.Context) map[int64]resource.StateUpgrader {
	schemaV0 := dhcpv4SubnetResourceSchemaV0()
	return map[int64]resource.StateUpgrader{
		0: {
			PriorSchema: &schemaV0,
			StateUpgrader: func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
				var oldState dhcpv4SubnetResourceModelV0
				resp.Diagnostics.Append(req.State.Get(ctx, &oldState)...)
				if resp.Diagnostics.HasError() {
					return
				}

				// Start from the defaults of every attribute added since version 0.
				defaults, err := convertDhcpv4SubnetStructToSchema(&kea.SubnetV4{})
				if err != nil {
					resp.Diagnostics.AddError("Unable to upgrade state", err.Error())
					return
				}
				m := *defaults
				m.Subnet = oldState.Subnet
				m.Pools = oldState.Pools
				m.ValidLifetime = types.Int64Null()
				m.MatchClientId = oldState.MatchClientId
				m.AutoCollect = oldState.AutoCollect
				m.Routers = oldState.Routers
				m.StaticRoutes = oldState.StaticRoutes
				m.DomainNameServers = oldState.DomainNameServers
				m.DomainName = oldState.DomainName
				m.DomainSearch = oldState.DomainSearch
				m.NTPServers = oldState.NTPServers
				m.TimeServers = oldState.TimeServers
				m.NextServer = oldState.NextServer
				m.TFTPServer = oldState.TFTPServer
				m.TFTPBootfile = oldState.TFTPBootfile
				m.Description = oldState.Description
				m.Id = oldState.Id
				newState := &dhcpv4SubnetResourceModel{dhcpv4SubnetModel: m}
				resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
			},
		},
	}
}
