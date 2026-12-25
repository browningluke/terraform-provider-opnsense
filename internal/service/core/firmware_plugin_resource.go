package core

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// firmwarePluginResource installs one plugin package (System > Firmware >
// Plugins). It is hand-written rather than a generic.Definition because
// install and remove are background jobs that wait for the configured
// timeout, and the generic Delete only receives the ID.

var _ resource.Resource = &firmwarePluginResource{}
var _ resource.ResourceWithConfigure = &firmwarePluginResource{}
var _ resource.ResourceWithImportState = &firmwarePluginResource{}

const firmwarePluginDefaultTimeout = 600

func newFirmwarePluginResource() resource.Resource { return &firmwarePluginResource{} }

type firmwarePluginResource struct{ client opnsense.Client }

type firmwarePluginResourceModel struct {
	Name    types.String `tfsdk:"name"`
	Timeout types.Int64  `tfsdk:"timeout"`
	Id      types.String `tfsdk:"id"`
}

func (r *firmwarePluginResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_firmware_plugin"
}

func (r *firmwarePluginResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Installs an OPNsense plugin package (System > Firmware > Plugins). " +
			"**Destroying this resource uninstalls the plugin** (the plugin's settings stay in the configuration). " +
			"Create and destroy wait for the firmware job to finish and then check the installed plugin list, " +
			"because OPNsense reports a failed job as finished too. Creating it for a plugin that is already installed adopts that plugin. " +
			"Plugins can't be installed while the core firmware is out of date.",
		Version: 1,
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				MarkdownDescription: "Plugin package name, e.g. `os-acme-client`. Changing it forces a new resource (the old plugin is uninstalled).",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^os-[A-Za-z0-9._+-]+$`), "must be a plugin package name starting with `os-`"),
				},
			},
			"timeout": schema.Int64Attribute{
				MarkdownDescription: "Seconds to wait for the install or remove job, counted from when no other firmware job is running. Defaults to `600`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(firmwarePluginDefaultTimeout),
				Validators:          []validator.Int64{int64validator.AtLeast(1)},
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "Same as `name`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *firmwarePluginResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	apiClient, ok := req.ProviderData.(*api.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *api.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData))
		return
	}
	r.client = opnsense.NewClient(apiClient)
}

func (r *firmwarePluginResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan firmwarePluginResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	name := plan.Name.ValueString()
	if err := runFirmwarePluginJob(ctx, r.client, name, true, plan.Timeout.ValueInt64()); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to install plugin %q: %s", name, err))
		return
	}
	plan.Id = types.StringValue(name)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *firmwarePluginResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state firmwarePluginResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	name := state.Id.ValueString()
	installed, err := firmwarePluginInstalled(ctx, r.client, name)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read plugin %q: %s", name, err))
		return
	}
	if !installed {
		resp.State.RemoveResource(ctx)
		return
	}
	state.Name = types.StringValue(name)
	if state.Timeout.IsNull() { // after import
		state.Timeout = types.Int64Value(firmwarePluginDefaultTimeout)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update only changes timeout: a new name replaces the resource.
func (r *firmwarePluginResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan firmwarePluginResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *firmwarePluginResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state firmwarePluginResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	name := state.Id.ValueString()
	if err := runFirmwarePluginJob(ctx, r.client, name, false, state.Timeout.ValueInt64()); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to remove plugin %q: %s", name, err))
	}
}

func (r *firmwarePluginResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// firmwareJobMu serialises this provider's firmware jobs: OPNsense silently
// drops a job started while another one runs.
// shortcut: local to this resource; move it to a shared helper if another
// resource starts firmware jobs (needs discussion first, see CONTRIBUTING).
var firmwareJobMu sync.Mutex

const firmwarePollInterval = 2 * time.Second

// runFirmwarePluginJob installs or removes a plugin and waits until the
// installed plugin list agrees.
func runFirmwarePluginJob(ctx context.Context, c opnsense.Client, name string, install bool, timeout int64) error {
	firmwareJobMu.Lock()
	defer firmwareJobMu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
	defer cancel()

	// Wait for jobs started outside Terraform (GUI, cron) to finish.
	if err := pollFirmware(ctx, func() (bool, error) {
		st, err := c.Core().FirmwareRunning(ctx)
		return err == nil && st.Status == "ready", err
	}); err != nil {
		return fmt.Errorf("waiting for another firmware job: %w", err)
	}

	// upgradestatus shows the previous job's log until the new one writes its own.
	before, err := c.Core().FirmwareUpgradeStatus(ctx)
	if err != nil {
		return err
	}
	start, action := c.Core().FirmwareRemove, "remove"
	if install {
		start, action = c.Core().FirmwareInstall, "install"
	}
	res, err := start(ctx, name)
	if err != nil {
		return err
	}
	if res.Status != "ok" {
		return fmt.Errorf("OPNsense refused the %s job: status %q", action, res.Status)
	}

	var log string
	if err := pollFirmware(ctx, func() (bool, error) {
		st, err := c.Core().FirmwareUpgradeStatus(ctx)
		if err != nil {
			return false, err
		}
		log = st.Log
		return st.Status == "done" && st.Log != before.Log, nil
	}); err != nil {
		return fmt.Errorf("waiting for the %s job (it may still be running): %w", action, err)
	}

	// A failed job also ends in ***DONE***, so check the result.
	installed, err := firmwarePluginInstalled(ctx, c, name)
	if err != nil {
		return err
	}
	if installed != install {
		state := "not installed"
		if installed {
			state = "still installed"
		}
		return fmt.Errorf("the %s job finished but the plugin is %s. Job log:\n%s", action, state, lastLines(log, 10))
	}
	return nil
}

func pollFirmware(ctx context.Context, done func() (bool, error)) error {
	for {
		if ok, err := done(); err != nil || ok {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(firmwarePollInterval):
		}
	}
}

func firmwarePluginInstalled(ctx context.Context, c opnsense.Client, name string) (bool, error) {
	info, err := c.Core().FirmwareInfo(ctx)
	if err != nil {
		return false, err
	}
	for _, p := range info.Plugin {
		if p.Name == name {
			return p.Installed == "1", nil
		}
	}
	return false, nil
}

func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}
