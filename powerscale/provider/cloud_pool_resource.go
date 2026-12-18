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

	"terraform-provider-powerscale/client"
	"terraform-provider-powerscale/powerscale/helper"
	"terraform-provider-powerscale/powerscale/models"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &CloudPoolResource{}
	_ resource.ResourceWithConfigure   = &CloudPoolResource{}
	_ resource.ResourceWithImportState = &CloudPoolResource{}
)

// NewCloudPoolResource creates a new resource.
func NewCloudPoolResource() resource.Resource {
	return &CloudPoolResource{}
}

// CloudPoolResource manages a CloudPools pool.
type CloudPoolResource struct {
	client *client.Client
}

// Metadata describes the resource arguments.
func (r *CloudPoolResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cloud_pool"
}

// Schema describes the resource arguments.
func (r *CloudPoolResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	computed := func(desc string) schema.StringAttribute {
		return schema.StringAttribute{Description: desc, MarkdownDescription: desc, Computed: true}
	}
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a CloudPools pool (`isi cloud pools`): the target a file pool policy archives files to" +
			" (`cloudpool_policy_action.pool` of `powerscale_filepool_policy`). It holds one cloud account of the same type." +
			cloudForceDeleteNote,
		Description: "Manages a CloudPools pool (isi cloud pools)." + cloudForceDeleteNote,
		Attributes: helper.KeepUnconfiguredSettings(map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Pool ID (its name).", MarkdownDescription: "Pool ID (its name).", Computed: true,
				PlanModifiers: []planmodifier.String{helper.IDFromName()},
			},
			"name": schema.StringAttribute{
				Description: "Unique name of the pool.", MarkdownDescription: "Unique name of the pool.", Required: true,
				Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"type": schema.StringAttribute{
				Description:         "Cloud protocol, the type of its account. Changing it replaces the pool.",
				MarkdownDescription: "Cloud protocol, the `type` of its account. Changing it replaces the pool.",
				Required:            true,
				Validators:          []validator.String{stringvalidator.OneOf(cloudTypes...)},
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"accounts": schema.ListAttribute{
				Description: "Names of the cloud accounts of the pool (OneFS takes exactly one).", MarkdownDescription: "Names of the cloud accounts of the pool (OneFS takes exactly one).",
				Required: true, ElementType: types.StringType,
				Validators: []validator.List{listvalidator.SizeAtLeast(1)},
			},
			"description": schema.StringAttribute{
				Description: "Description of the pool.", MarkdownDescription: "Description of the pool.", Optional: true, Computed: true,
			},
			"vendor": schema.StringAttribute{
				Description: "Identifier of the cloud vendor.", MarkdownDescription: "Identifier of the cloud vendor.", Optional: true, Computed: true,
			},
			"acknowledge_force_delete": schema.BoolAttribute{
				Description:         "Allow destroying the pool, knowing that the files archived through it may no longer be recalled. Defaults to false.",
				MarkdownDescription: "Allow destroying the pool, knowing that the files archived through it may no longer be recalled. Defaults to `false`.",
				Optional:            true, Computed: true, Default: booldefault.StaticBool(false),
			},
			"state":            computed("State of the pool as OneFS last checked it."),
			"state_details":    computed("Details of the state."),
			"birth_cluster_id": computed("GUID of the cluster that created the pool."),
		}),
	}
}

// Configure gets the client.
func (r *CloudPoolResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *CloudPoolResource) read(ctx context.Context, id string, state *models.CloudPoolResourceModel) (bool, error) {
	pool, err := helper.GetCloudPool(ctx, r.client, id)
	if helper.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	helper.CloudPoolState(pool, state)
	return true, nil
}

// Create creates the pool.
func (r *CloudPoolResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan models.CloudPoolResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := helper.CreateCloudPool(ctx, r.client, &plan); err != nil {
		resp.Diagnostics.AddError("Error creating the cloud pool", err.Error())
		return
	}
	state := plan
	if found, err := r.read(ctx, plan.Name.ValueString(), &state); err != nil || !found {
		resp.Diagnostics.AddError("Error reading the cloud pool after creating it", fmt.Sprint(err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Read refreshes the state.
func (r *CloudPoolResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state models.CloudPoolResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	found, err := r.read(ctx, state.ID.ValueString(), &state)
	if err != nil {
		resp.Diagnostics.AddError("Error reading the cloud pool", err.Error())
		return
	}
	if !found {
		// deleted outside Terraform: plan to create it again
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update changes the pool in place.
func (r *CloudPoolResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state models.CloudPoolResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := helper.UpdateCloudPool(ctx, r.client, &state, &plan); err != nil {
		resp.Diagnostics.AddError("Error updating the cloud pool", err.Error())
		return
	}
	newState := plan
	if found, err := r.read(ctx, plan.Name.ValueString(), &newState); err != nil || !found {
		resp.Diagnostics.AddError("Error reading the cloud pool after updating it", fmt.Sprint(err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

// Delete deletes the pool, only when the state acknowledges the loss of the archived data.
func (r *CloudPoolResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state models.CloudPoolResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !state.AcknowledgeForceDelete.ValueBool() {
		resp.Diagnostics.AddError("Cloud pool not deleted",
			fmt.Sprintf("Deleting the cloud pool %s may make the files archived through it impossible to recall. To delete it,"+
				" set acknowledge_force_delete = true, apply, then destroy.", state.Name.ValueString()))
		return
	}
	if err := helper.DeleteCloudPool(ctx, r.client, state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error deleting the cloud pool", err.Error())
	}
}

// ImportState imports a pool by name.
func (r *CloudPoolResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("acknowledge_force_delete"), types.BoolValue(false))...)
}
