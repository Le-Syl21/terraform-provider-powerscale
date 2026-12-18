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

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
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
	_ resource.Resource                = &CloudAccountResource{}
	_ resource.ResourceWithConfigure   = &CloudAccountResource{}
	_ resource.ResourceWithImportState = &CloudAccountResource{}
)

// cloudTypes are the cloud protocols OneFS knows (9.16).
var cloudTypes = []string{"isilon", "ecs", "virtustream", "azure", "s3", "c2s-s3", "google", "alibaba-cloud"}

// cloudForceDeleteNote explains why destroying a CloudPools account or pool needs an explicit acknowledgement.
const cloudForceDeleteNote = " Destroying it fails unless `acknowledge_force_delete` is `true` in the state (set it and apply first):" +
	" OneFS only deletes an account or a pool when told that the data archived through it may be lost, as the files" +
	" stubbed on the cluster can no longer be recalled once the account is gone."

// NewCloudAccountResource creates a new resource.
func NewCloudAccountResource() resource.Resource {
	return &CloudAccountResource{}
}

// CloudAccountResource manages a CloudPools account.
type CloudAccountResource struct {
	client *client.Client
}

// Metadata describes the resource arguments.
func (r *CloudAccountResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cloud_account"
}

// Schema describes the resource arguments.
func (r *CloudAccountResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	computed := func(desc string) schema.StringAttribute {
		return schema.StringAttribute{Description: desc, MarkdownDescription: desc, Computed: true}
	}
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a CloudPools account (`isi cloud accounts`): the credentials and the location of a cloud" +
			" storage that a cloud pool archives files to. A PowerScale cluster can be the target through its S3 service" +
			" (`type = \"ecs\"`)." + cloudForceDeleteNote,
		Description: "Manages a CloudPools account (isi cloud accounts)." + cloudForceDeleteNote,
		Attributes: helper.KeepUnconfiguredSettings(map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Account ID (its name).", MarkdownDescription: "Account ID (its name).", Computed: true,
				PlanModifiers: []planmodifier.String{helper.IDFromName()},
			},
			"name": schema.StringAttribute{
				Description: "Unique name of the account.", MarkdownDescription: "Unique name of the account.", Required: true,
				Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"type": schema.StringAttribute{
				Description:         "Cloud protocol: isilon, ecs (Dell ECS, or any S3 service such as the one of a PowerScale cluster), virtustream, azure, s3, c2s-s3, google, alibaba-cloud. Changing it replaces the account.",
				MarkdownDescription: "Cloud protocol: `isilon`, `ecs` (Dell ECS, or any S3 service such as the one of a PowerScale cluster), `virtustream`, `azure`, `s3`, `c2s-s3`, `google`, `alibaba-cloud`. Changing it replaces the account.",
				Required:            true,
				Validators:          []validator.String{stringvalidator.OneOf(cloudTypes...)},
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"uri": schema.StringAttribute{
				Description: "URI of the cloud storage, e.g. https://cluster2:9021.", MarkdownDescription: "URI of the cloud storage, e.g. `https://cluster2:9021`.",
				Required: true,
			},
			"account_username": schema.StringAttribute{
				Description: "User name (access key ID for S3-like services) to authenticate with.", MarkdownDescription: "User name (access key ID for S3-like services) to authenticate with.",
				Required: true,
			},
			"key_wo": schema.StringAttribute{
				Description:         "Write-only authentication key (secret key for S3-like services): never stored in the Terraform plan or state (Terraform 1.11 or later). Needed to create the account; sent again whenever key_wo_version changes.",
				MarkdownDescription: "Write-only authentication key (secret key for S3-like services): never stored in the Terraform plan or state (Terraform 1.11 or later). Needed to create the account; sent again whenever `key_wo_version` changes.",
				Optional:            true,
				Sensitive:           true,
				WriteOnly:           true,
			},
			"key_wo_version": schema.Int64Attribute{
				Description: "Version of key_wo. Change it (for example increment it) to send a new key_wo to the cluster.", MarkdownDescription: "Version of `key_wo`. Change it (for example increment it) to send a new `key_wo` to the cluster.",
				Optional:   true,
				Validators: []validator.Int64{int64validator.AtLeast(0), int64validator.AlsoRequires(path.MatchRoot("key_wo"))},
			},
			"account_id": schema.StringAttribute{
				Description: "(s3 only) Numeric ID of the account.", MarkdownDescription: "(`s3` only) Numeric ID of the account.",
				Optional: true, Computed: true,
			},
			"storage_region": schema.StringAttribute{
				Description: "Region of the account, as the cloud provider names it (e.g. us-east-1).", MarkdownDescription: "Region of the account, as the cloud provider names it (e.g. `us-east-1`).",
				Optional: true, Computed: true,
			},
			"telemetry_bucket": schema.StringAttribute{
				Description: "(s3 only) Bucket the provider puts usage reports in.", MarkdownDescription: "(`s3` only) Bucket the provider puts usage reports in.",
				Optional: true, Computed: true,
			},
			"proxy": schema.StringAttribute{
				Description: "ID or name of the network proxy to reach the cloud through.", MarkdownDescription: "ID or name of the network proxy to reach the cloud through.",
				Optional: true, Computed: true,
			},
			"enabled": schema.BoolAttribute{
				Description: "Whether the account is enabled.", MarkdownDescription: "Whether the account is enabled.",
				Optional: true, Computed: true,
			},
			"skip_ssl_validation": schema.BoolAttribute{
				Description: "Skip the verification of the cloud's TLS certificate (a self-signed certificate, for instance).", MarkdownDescription: "Skip the verification of the cloud's TLS certificate (a self-signed certificate, for instance).",
				Optional: true, Computed: true,
			},
			"acknowledge_force_delete": schema.BoolAttribute{
				Description:         "Allow destroying the account, knowing that the files archived through it can no longer be recalled. Defaults to false.",
				MarkdownDescription: "Allow destroying the account, knowing that the files archived through it can no longer be recalled. Defaults to `false`.",
				Optional:            true, Computed: true, Default: booldefault.StaticBool(false),
			},
			"bucket":           computed("Data bucket OneFS created on the cloud for this cluster."),
			"metadata_bucket":  computed("Metadata bucket OneFS created on the cloud for this cluster."),
			"pool":             computed("Cloud pool the account belongs to."),
			"state":            computed("State of the account as OneFS last checked it (OK when it reached the cloud)."),
			"state_details":    computed("Details of the state."),
			"birth_cluster_id": computed("GUID of the cluster that created the account."),
		}),
	}
}

// Configure gets the client.
func (r *CloudAccountResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *CloudAccountResource) read(ctx context.Context, id string, state *models.CloudAccountResourceModel) (bool, error) {
	account, err := helper.GetCloudAccount(ctx, r.client, id)
	if helper.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	helper.CloudAccountState(account, state)
	return true, nil
}

// Create creates the account.
func (r *CloudAccountResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan models.CloudAccountResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	key, diags := helper.WriteOnlyString(ctx, req.Config, path.Root("key_wo"), true)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if key == nil {
		// optional in the schema so that an imported account (whose key cannot be read) plans cleanly
		resp.Diagnostics.AddAttributeError(path.Root("key_wo"), "Missing key_wo", "key_wo is needed to create a cloud account.")
		return
	}
	if err := helper.CreateCloudAccount(ctx, r.client, &plan, key); err != nil {
		resp.Diagnostics.AddError("Error creating the cloud account", err.Error())
		return
	}
	state := plan
	if found, err := r.read(ctx, plan.Name.ValueString(), &state); err != nil || !found {
		resp.Diagnostics.AddError("Error reading the cloud account after creating it", fmt.Sprint(err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Read refreshes the state.
func (r *CloudAccountResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state models.CloudAccountResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	found, err := r.read(ctx, state.ID.ValueString(), &state)
	if err != nil {
		resp.Diagnostics.AddError("Error reading the cloud account", err.Error())
		return
	}
	if !found {
		// deleted outside Terraform: plan to create it again
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update changes the account in place.
func (r *CloudAccountResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state models.CloudAccountResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	key, diags := helper.WriteOnlyString(ctx, req.Config, path.Root("key_wo"), !plan.KeyWOVersion.Equal(state.KeyWOVersion))
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := helper.UpdateCloudAccount(ctx, r.client, &state, &plan, key); err != nil {
		resp.Diagnostics.AddError("Error updating the cloud account", err.Error())
		return
	}
	newState := plan
	if found, err := r.read(ctx, plan.Name.ValueString(), &newState); err != nil || !found {
		resp.Diagnostics.AddError("Error reading the cloud account after updating it", fmt.Sprint(err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

// Delete deletes the account, only when the state acknowledges the loss of the archived data.
func (r *CloudAccountResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state models.CloudAccountResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !state.AcknowledgeForceDelete.ValueBool() {
		resp.Diagnostics.AddError("Cloud account not deleted",
			fmt.Sprintf("Deleting the cloud account %s makes the files archived through it impossible to recall. To delete it,"+
				" set acknowledge_force_delete = true, apply, then destroy.", state.Name.ValueString()))
		return
	}
	if err := helper.DeleteCloudAccount(ctx, r.client, state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error deleting the cloud account", err.Error())
	}
}

// ImportState imports an account by name.
func (r *CloudAccountResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("acknowledge_force_delete"), types.BoolValue(false))...)
}
