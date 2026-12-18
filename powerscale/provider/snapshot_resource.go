/*
Copyright (c) 2023-2024 Dell Inc., or its subsidiaries. All Rights Reserved.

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
	powerscale "dell/powerscale-go-client"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"
	"terraform-provider-powerscale/client"
	"terraform-provider-powerscale/powerscale/constants"
	"terraform-provider-powerscale/powerscale/helper"
	"terraform-provider-powerscale/powerscale/models"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &SnapshotResource{}
var _ resource.ResourceWithImportState = &SnapshotResource{}
var _ resource.ResourceWithUpgradeState = &SnapshotResource{}

// NewSnapshotResource creates a new resource.
func NewSnapshotResource() resource.Resource {
	return &SnapshotResource{}
}

// SnapshotResource defines the resource implementation.
type SnapshotResource struct {
	client *client.Client
}

// Metadata describes the resource arguments.
func (r *SnapshotResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_snapshot"
}

// Schema describes the resource arguments.
func (r *SnapshotResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// version 1: set_expires is write-only
		Version: 1,
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: "This resource is used to manage the Snapshot entity of PowerScale Array. We can Create, Update and Delete the Snapshot using this resource. We can also import an existing Snapshot from PowerScale array. PowerScale Snapshots is a logical pointer to data that is stored on a cluster at a specific point in time.",
		Description:         "This resource is used to manage the Snapshot entity of PowerScale Array. We can Create, Update and Delete the Snapshot using this resource. We can also import an existing Snapshot from PowerScale array. PowerScale Snapshots is a logical pointer to data that is stored on a cluster at a specific point in time.",

		Attributes: map[string]schema.Attribute{
			"path": schema.StringAttribute{
				Description:         "The /ifs path snapshotted. Changing it takes a new snapshot (the snapshot is replaced).",
				MarkdownDescription: "The /ifs path snapshotted. Changing it takes a new snapshot (the snapshot is replaced).",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"zone": schema.StringAttribute{
				Description:         "The access zone of the snapshot, for a path inside a zone made zone-aware for snapshots (snapshot_zone_aware, OneFS 9.16 and later): an administrator of the System zone can only reach those snapshots with their zone. Not needed when the provider is connected to that zone. Changing it replaces the snapshot.",
				MarkdownDescription: "The access zone of the snapshot, for a path inside a zone made zone-aware for snapshots (`snapshot_zone_aware`, OneFS 9.16 and later): an administrator of the System zone can only reach those snapshots with their zone. Not needed when the provider is connected to that zone. Changing it replaces the snapshot.",
				Optional:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"alias": schema.StringAttribute{
				Description:         "The name of the alias, none for real snapshots.",
				MarkdownDescription: "The name of the alias, none for real snapshots.",
				Computed:            true,
			},
			"name": schema.StringAttribute{
				Description:         "The user or system supplied snapshot name. This will be null for snapshots pending delete. Only alphanumeric characters, underscores ( _ ), and hyphens (-) are allowed.",
				MarkdownDescription: "The user or system supplied snapshot name. This will be null for snapshots pending delete. Only alphanumeric characters, underscores ( _ ), and hyphens (-) are allowed.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Validators: []validator.String{
					stringvalidator.LengthAtMost(255),
					stringvalidator.RegexMatches(
						regexp.MustCompile(`^[a-zA-Z0-9_\-$@#&]*$`),
						"must contain only alphanumeric characters and _-$@#&",
					),
				},
			},
			"set_expires": schema.StringAttribute{
				Description:         "The amount of time before the snapshot expires and becomes eligible for automatic deletion, counted from its creation: Never (default), 1 Day, 1 Week or 1 Month. Write-only (Terraform 1.11 or later): it is only used to create the snapshot and is not stored in the state, so changing it later does nothing; set expires to move the expiry of an existing snapshot.",
				MarkdownDescription: "The amount of time before the snapshot expires and becomes eligible for automatic deletion, counted from its creation: `Never` (default), `1 Day`, `1 Week` or `1 Month`. Write-only (Terraform 1.11 or later): it is only used to create the snapshot and is not stored in the state, so changing it later does nothing; set `expires` to move the expiry of an existing snapshot.",
				Optional:            true,
				WriteOnly:           true,
				Validators: []validator.String{
					stringvalidator.OneOf("Never", "1 Day", "1 Week", "1 Month"),
				},
			},
			"expires": schema.Int64Attribute{
				Description:         "The Unix Epoch time the snapshot expires and becomes eligible for automatic deletion; 0 means it never expires. Set it to change the expiry; at creation it takes precedence over set_expires. Left out of the configuration, the expiry the snapshot has is kept.",
				MarkdownDescription: "The Unix Epoch time the snapshot expires and becomes eligible for automatic deletion; `0` means it never expires. Set it to change the expiry; at creation it takes precedence over `set_expires`. Left out of the configuration, the expiry the snapshot has is kept.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
				Validators:          []validator.Int64{int64validator.Between(0, math.MaxInt32)},
			},
			"created": schema.Int64Attribute{
				Description:         "The Unix Epoch time the snapshot was created.",
				MarkdownDescription: "The Unix Epoch time the snapshot was created.",
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"has_locks": schema.BoolAttribute{
				Description:         "True if the snapshot has one or more locks present see, see the locks subresource of a snapshot for a list of lock.",
				MarkdownDescription: "True if the snapshot has one or more locks present see, see the locks subresource of a snapshot for a list of lock.",
				Computed:            true,
			},
			"id": schema.StringAttribute{
				Description:         "The system ID given to the snapshot. This is useful for tracking the status of delete pending snapshots.",
				MarkdownDescription: "The system ID given to the snapshot. This is useful for tracking the status of delete pending snapshots.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},

			"pct_filesystem": schema.NumberAttribute{
				Description:         "Percentage of /ifs used for storing this snapshot.",
				MarkdownDescription: "Percentage of /ifs used for storing this snapshot.",
				Computed:            true,
			},
			"pct_reserve": schema.NumberAttribute{
				Description:         "Percentage of configured snapshot reserved used for storing this snapshot.",
				MarkdownDescription: "Percentage of configured snapshot reserved used for storing this snapshot.",
				Computed:            true,
			},
			"shadow_bytes": schema.Int64Attribute{
				Description:         "The amount of shadow bytes referred to by this snapshot.",
				MarkdownDescription: "The amount of shadow bytes referred to by this snapshot.",
				Computed:            true,
			},
			"schedule": schema.StringAttribute{
				Description:         "The name of the schedule used to create this snapshot, if applicable.",
				MarkdownDescription: "The name of the schedule used to create this snapshot, if applicable.",
				Computed:            true,
			},
			"size": schema.Int64Attribute{
				Description:         "The amount of storage in bytes used to store this snapshot.",
				MarkdownDescription: "The amount of storage in bytes used to store this snapshot.",
				Computed:            true,
			},
			"state": schema.StringAttribute{
				Description:         "Snapshot state.",
				MarkdownDescription: "Snapshot state.",
				Computed:            true,
			},
			"target_id": schema.Int64Attribute{
				Description:         "The ID of the snapshot pointed to if this is an alias. 18446744073709551615 (max uint64) is returned for an alias to the live filesystem.",
				MarkdownDescription: "The ID of the snapshot pointed to if this is an alias. 18446744073709551615 (max uint64) is returned for an alias to the live filesystem.",
				Computed:            true,
			},
			"target_name": schema.StringAttribute{
				Description:         "The name of the snapshot pointed to if this is an alias.",
				MarkdownDescription: "The name of the snapshot pointed to if this is an alias.",
				Computed:            true,
			},
		},
	}
}

// Configure configures the resource.
func (r *SnapshotResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	pscaleClient, ok := req.ProviderData.(*client.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *http.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = pscaleClient
}

// Create allocates the resource.
func (r *SnapshotResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Info(ctx, "creating snapshot")
	var plan *models.SnapshotDetailModel
	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)

	if resp.Diagnostics.HasError() {

		return
	}
	if err := helper.CheckSnapshotZone(r.client, plan.Zone.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error creating snapshot", err.Error())
		return
	}
	// set_expires is write-only: only the configuration holds it
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("set_expires"), &plan.SetExpires)...)
	if resp.Diagnostics.HasError() {
		return
	}
	result, err := helper.CreateSnapshot(ctx, r.client, plan)
	if err != nil {
		errStr := constants.CreateSnapshotErrorMessage + " with error: "
		message := helper.GetErrorString(err, errStr)
		resp.Diagnostics.AddError(
			"Error creating snapshot",
			message,
		)
		return
	}

	state, err := helper.SnapshotResourceDetailMapper(ctx, *result)
	if err != nil {
		resp.Diagnostics.AddError(constants.CreateSnapshotErrorMessage+" with error: ", err.Error())
		return
	}
	state.Zone = plan.Zone
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Read reads the resource state.
func (r *SnapshotResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	tflog.Info(ctx, "reading snapshot")
	var plan *models.SnapshotDetailModel

	// Read Terraform prior state plan into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &plan)...)

	if resp.Diagnostics.HasError() {
		return
	}

	result, err := helper.GetSpecificSnapshot(ctx, r.client, plan.ID.ValueString(), plan.Zone.ValueString())
	if err != nil {
		if helper.IsNotFound(err) {
			tflog.Info(ctx, "object not found on the cluster, removing it from the state")
			resp.State.RemoveResource(ctx)
			return
		}
		errStr := constants.ReadSnapshotErrorMessage + " with error: "
		message := helper.GetErrorString(err, errStr)
		resp.Diagnostics.AddError(
			"Error getting the list of snapshots",
			message,
		)
		return
	}

	// a deleted snapshot that something still holds (a lock, a writable snapshot being removed) stays listed, without
	// its name, in the "deleting" state until OneFS frees it: it is gone for Terraform
	if result.State == "deleting" {
		tflog.Info(ctx, "snapshot pending delete on the cluster, removing it from the state")
		resp.State.RemoveResource(ctx)
		return
	}
	state, err := helper.SnapshotResourceDetailMapper(ctx, result)
	if err != nil {
		resp.Diagnostics.AddError(constants.ReadSnapshotErrorMessage+" with error: ", err.Error())
		return
	}
	state.Zone = plan.Zone
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update updates the resource state Path, Name, AuthProviders.
func (r *SnapshotResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	tflog.Info(ctx, "updating snapshot")
	var plan *models.SnapshotDetailModel
	var state *models.SnapshotDetailModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Read the state
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Populate the Edit Parameters: only what changed (the path change replaces the snapshot)
	editVal := powerscale.V1SnapshotSnapshotExtendedExtended{}
	changed := false
	if !plan.Name.IsUnknown() && !plan.Name.Equal(state.Name) {
		editVal.Name = plan.Name.ValueStringPointer()
		changed = true
	}
	if !plan.Expires.IsUnknown() && !plan.Expires.IsNull() && !plan.Expires.Equal(state.Expires) {
		expire := int32(plan.Expires.ValueInt64()) // #nosec G115 --- validated in the schema
		editVal.Expires = &expire
		changed = true
	}
	if changed {
		err := helper.ModifySnapshot(ctx, r.client, state.ID.ValueString(), editVal, state.Zone.ValueString())
		if err != nil {
			errStr := constants.UpdateSnapshotErrorMessage + " with error: "
			message := helper.GetErrorString(err, errStr)
			resp.Diagnostics.AddError(
				"Error editing snapshot",
				message,
			)
			return
		}
	}
	result, err := helper.GetSpecificSnapshot(ctx, r.client, state.ID.ValueString(), state.Zone.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error editing snapshot",
			helper.GetErrorString(err, constants.ReadSnapshotErrorMessage+" with error: "))
		return
	}
	newState, err := helper.SnapshotResourceDetailMapper(ctx, result)
	if err != nil {
		resp.Diagnostics.AddError(constants.ReadSnapshotErrorMessage+" with error: ", err.Error())
		return
	}
	newState.Zone = state.Zone
	state = &newState
	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Delete deletes the resource.
func (r *SnapshotResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	tflog.Info(ctx, "deleting snapshot")
	var data *models.SnapshotDetailModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	err := helper.DeleteSnapshot(ctx, r.client, data.ID.ValueString(), data.Zone.ValueString())
	if err != nil && !helper.IsNotFound(err) {
		errStr := constants.DeleteSnapshotErrorMessage + " with error: "
		message := helper.GetErrorString(err, errStr)
		resp.Diagnostics.AddError(
			"Error deleting snapshot",
			message,
		)
	}
}

// ImportState imports the resource state.
func (r *SnapshotResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// "<zone>:<id>" imports a snapshot of a zone-aware access zone
	zone, id := "", req.ID
	if i := strings.LastIndex(req.ID, ":"); i >= 0 {
		zone, id = req.ID[:i], req.ID[i+1:]
	}
	if err := helper.CheckSnapshotZone(r.client, zone); err != nil {
		resp.Diagnostics.AddError("Error importing snapshot", err.Error())
		return
	}
	result, err := helper.GetSpecificSnapshot(ctx, r.client, id, zone)
	if err != nil {
		resp.Diagnostics.AddError("Error importing snapshot",
			helper.GetErrorString(err, constants.ReadSnapshotErrorMessage+" with error: "))
		return
	}
	state, err := helper.SnapshotResourceDetailMapper(ctx, result)
	if err != nil {
		resp.Diagnostics.AddError(constants.ReadSnapshotErrorMessage+" with error: ", err.Error())
		return
	}
	state.Zone = types.StringNull()
	if zone != "" {
		state.Zone = types.StringValue(zone)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// UpgradeState clears set_expires from the states written before it became write-only: Terraform refuses a state
// that holds a write-only value.
func (r *SnapshotResource) UpgradeState(_ context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{
		0: {
			StateUpgrader: func(_ context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
				var raw map[string]any
				if err := json.Unmarshal(req.RawState.JSON, &raw); err != nil {
					resp.Diagnostics.AddError("Error upgrading the snapshot state", err.Error())
					return
				}
				raw["set_expires"] = nil
				upgraded, err := json.Marshal(raw)
				if err != nil {
					resp.Diagnostics.AddError("Error upgrading the snapshot state", err.Error())
					return
				}
				resp.DynamicValue = &tfprotov6.DynamicValue{JSON: upgraded}
			},
		},
	}
}
