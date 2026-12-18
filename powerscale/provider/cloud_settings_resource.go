/*
Copyright (c) 2026 Dell Inc., or its subsidiaries. All Rights Reserved.

Licensed under the Mozilla Public License Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://mozilla.org/MPL/2.0/


Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package provider

import (
	"context"
	"fmt"
	"math"

	"terraform-provider-powerscale/client"
	"terraform-provider-powerscale/powerscale/helper"
	"terraform-provider-powerscale/powerscale/models"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var (
	_ resource.Resource                = &CloudSettingsResource{}
	_ resource.ResourceWithConfigure   = &CloudSettingsResource{}
	_ resource.ResourceWithImportState = &CloudSettingsResource{}
)

// NewCloudSettingsResource creates a new resource.
func NewCloudSettingsResource() resource.Resource {
	return &CloudSettingsResource{}
}

// CloudSettingsResource manages the cluster-wide CloudPools settings.
type CloudSettingsResource struct {
	client *client.Client
}

// Metadata describes the resource arguments.
func (r *CloudSettingsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cloud_settings"
}

// cloudSettingsAttributes are the defaults new file pool policies take for their cloud parameters, as
// `isi cloud settings modify --default-*` sets them. computed is true for the data source.
func cloudSettingsAttributes() map[string]schema.Attribute {
	seconds := func(desc string) schema.Int64Attribute {
		return schema.Int64Attribute{Description: desc + " In seconds.", MarkdownDescription: desc + " In seconds.",
			Optional: true, Computed: true, Validators: []validator.Int64{int64validator.Between(0, math.MaxInt32)}}
	}
	flag := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{Description: desc, MarkdownDescription: desc, Optional: true, Computed: true}
	}
	return map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Description: "Always cloud_settings.", MarkdownDescription: "Always `cloud_settings`.", Computed: true,
			PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		},
		"default_archive_snapshot_files": flag("Whether files that have snapshots are archived."),
		"default_compression_enabled":    flag("Whether archived data is compressed."),
		"default_encryption_enabled":     flag("Whether archived data is encrypted."),
		"default_data_retention":         seconds("How long cloud data is kept after the stub that points to it is deleted."),
		"default_full_backup_retention":  seconds("How long cloud data is kept after a full NDMP backup of its stub."),
		"default_incremental_backup_retention": seconds("How long cloud data is kept after a SyncIQ replication or an" +
			" incremental NDMP backup of its stub."),
		"default_writeback_frequency": seconds("How long OneFS waits before writing local changes of an archived file back to the cloud."),
		"default_cache_expiration":    seconds("How long recalled data stays in the local cache."),
		"default_cache_read_ahead": schema.StringAttribute{
			Description: "Cache read ahead: partial or full.", MarkdownDescription: "Cache read ahead: `partial` or `full`.",
			Optional: true, Computed: true, Validators: []validator.String{stringvalidator.OneOf("partial", "full")},
		},
		"default_cache_type": schema.StringAttribute{
			Description: "Cache type: cached or no-cache.", MarkdownDescription: "Cache type: `cached` or `no-cache`.",
			Optional: true, Computed: true, Validators: []validator.String{stringvalidator.OneOf("cached", "no-cache")},
		},
	}
}

// Schema describes the resource arguments.
func (r *CloudSettingsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	desc := "Manages the cluster-wide CloudPools settings (`isi cloud settings`): the defaults a file pool policy takes" +
		" for the cloud parameters its `cloudpool_policy_action` leaves out." + singletonDestroyNote
	resp.Schema = schema.Schema{
		MarkdownDescription: desc,
		Description:         desc,
		Attributes:          helper.KeepUnconfiguredSettings(cloudSettingsAttributes()),
	}
}

// Configure gets the client.
func (r *CloudSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", fmt.Sprintf("Expected *client.Client, got: %T.", req.ProviderData))
		return
	}
	r.client = c
}

func (r *CloudSettingsResource) apply(ctx context.Context, plan *models.CloudSettingsResourceModel) error {
	if err := helper.UpdateCloudSettings(ctx, r.client, plan); err != nil {
		return err
	}
	settings, err := helper.GetCloudSettings(ctx, r.client)
	if err != nil {
		return err
	}
	helper.CloudSettingsState(settings, plan)
	return nil
}

// Create applies the configured settings.
func (r *CloudSettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan models.CloudSettingsResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.apply(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Error applying the cloud settings", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read refreshes the state.
func (r *CloudSettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state models.CloudSettingsResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	settings, err := helper.GetCloudSettings(ctx, r.client)
	if err != nil {
		resp.Diagnostics.AddError("Error reading the cloud settings", err.Error())
		return
	}
	helper.CloudSettingsState(settings, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update applies the configured settings.
func (r *CloudSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan models.CloudSettingsResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.apply(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Error applying the cloud settings", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete only forgets the settings: OneFS cannot delete them.
func (r *CloudSettingsResource) Delete(ctx context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.State.RemoveResource(ctx)
}

// ImportState imports the settings (any ID).
func (r *CloudSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), "cloud_settings")...)
}
