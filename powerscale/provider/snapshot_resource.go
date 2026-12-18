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
	"fmt"
	"regexp"
	"terraform-provider-powerscale/client"
	"terraform-provider-powerscale/powerscale/constants"
	"terraform-provider-powerscale/powerscale/helper"
	"terraform-provider-powerscale/powerscale/models"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &SnapshotResource{}
var _ resource.ResourceWithImportState = &SnapshotResource{}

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
				Description:         "The amount of time before the snapshot will expire and be eligible for automatic deletion, counted from the apply that sets or changes it. Defaults to Never at creation. Left out of the configuration, the expiry of an existing snapshot is kept. After an import it is Never for a snapshot that does not expire, null otherwise; the first apply after the import then records the configured value without moving the expiry.",
				MarkdownDescription: "The amount of time before the snapshot will expire and be eligible for automatic deletion, counted from the apply that sets or changes it. Defaults to `Never` at creation. Left out of the configuration, the expiry of an existing snapshot is kept. After an import it is `Never` for a snapshot that does not expire, null otherwise; the first apply after the import then records the configured value without moving the expiry.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{setExpiresDefault{}},
				Validators: []validator.String{
					stringvalidator.OneOf("Never", "1 Day", "1 Week", "1 Month"),
				},
			},
			"expires": schema.Int64Attribute{
				Description:         "The Unix Epoch time the snapshot will expire and be eligible for automatic deletion.",
				MarkdownDescription: "The Unix Epoch time the snapshot will expire and be eligible for automatic deletion.",
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{helper.UseInt64StateUnlessChanged(path.Root("set_expires"))},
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
	state.SetExpires = plan.SetExpires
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

	result, err := helper.GetSpecificSnapshot(ctx, r.client, plan.ID.ValueString())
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
	state.SetExpires = plan.SetExpires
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
	// the expiry only moves when set_expires changes (a rename keeps it); after an import set_expires is null, as it
	// cannot be read back: the configured value is then recorded without moving the expiry the snapshot has
	if !plan.SetExpires.IsNull() && !plan.SetExpires.IsUnknown() && !state.SetExpires.IsNull() && !plan.SetExpires.Equal(state.SetExpires) {
		expire, err := helper.CalclulateExpire(plan.SetExpires.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("Error editing snapshot", err.Error())
			return
		}
		editVal.Expires = &expire
		changed = true
	}
	if changed {
		err := helper.ModifySnapshot(ctx, r.client, state.ID.ValueString(), editVal)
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
	result, err := helper.GetSpecificSnapshot(ctx, r.client, state.ID.ValueString())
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
	state = &newState
	state.SetExpires = plan.SetExpires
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

	deleteParam := r.client.PscaleOpenAPIClient.SnapshotApi.DeleteSnapshotv1SnapshotSnapshot(ctx, data.ID.ValueString())
	_, err := deleteParam.Execute()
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
	result, err := helper.GetSpecificSnapshot(ctx, r.client, req.ID)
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
	// set_expires is relative to the apply that set it: only "Never" can be told from the cluster
	state.SetExpires = types.StringNull()
	if state.Expires.ValueInt64() == 0 {
		state.SetExpires = types.StringValue("Never")
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// setExpiresDefault plans set_expires: Never for a new snapshot left without one (OneFS default), and the recorded
// value for an existing snapshot whose configuration leaves it out, so that its expiry is kept.
type setExpiresDefault struct{}

func (m setExpiresDefault) Description(_ context.Context) string {
	return "Defaults to Never at creation; left out of the configuration, the recorded value is kept."
}

func (m setExpiresDefault) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m setExpiresDefault) PlanModifyString(_ context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if !req.ConfigValue.IsNull() {
		return
	}
	if req.State.Raw.IsNull() {
		resp.PlanValue = types.StringValue("Never")
		return
	}
	resp.PlanValue = req.StateValue
}
