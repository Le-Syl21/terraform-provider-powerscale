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
	"fmt"
	"regexp"
	"terraform-provider-powerscale/client"

	"terraform-provider-powerscale/powerscale/constants"
	"terraform-provider-powerscale/powerscale/helper"
	"terraform-provider-powerscale/powerscale/models"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &FileSystemResource{}
var _ resource.ResourceWithImportState = &FileSystemResource{}

// NewFileSystemResource creates a new data source.
func NewFileSystemResource() resource.Resource {
	return &FileSystemResource{}
}

// FileSystemResource defines the data source implementation.
type FileSystemResource struct {
	client *client.Client
}

// Metadata describes the data source arguments.
func (r *FileSystemResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_filesystem"
}

// Schema describes the resource arguments.
func (r *FileSystemResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: "This resource is used to manage the FileSystem (Namespace directory) entity of PowerScale Array. We can Create, Update and Delete the FileSystem using this resource. We can also import an existing FileSystem from PowerScale array. Changing name or directory_path moves the directory in place, with its contents. Destroy removes the directory only when it is empty: OneFS refuses to delete a directory that holds data, and the error is reported. OneFS only lets root give a directory to another owner: connected as another user (admin for example), set owner and group to that user, or connect the provider as root to manage them.",
		Description:         "This resource is used to manage the FileSystem (Namespace directory) entity of PowerScale Array. We can Create, Update and Delete the FileSystem using this resource. We can also import an existing FileSystem from PowerScale array. Changing name or directory_path moves the directory in place, with its contents. Destroy removes the directory only when it is empty: OneFS refuses to delete a directory that holds data, and the error is reported. OneFS only lets root give a directory to another owner: connected as another user (admin for example), set owner and group to that user, or connect the provider as root to manage them.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:         "FileSystem identifier. Unique identifier for the FileSystem(Namespace directory)",
				MarkdownDescription: "FileSystem identifier. Unique identifier for the FileSystem(Namespace directory)",
				Computed:            true,
				Optional:            true,
				PlanModifiers:       []planmodifier.String{helper.UseStringStateUnlessChanged(path.Root("name"), path.Root("directory_path"))},
			},
			"name": schema.StringAttribute{
				Description:         "FileSystem directory name",
				MarkdownDescription: "FileSystem directory name",
				Required:            true,
			},
			"full_path": schema.StringAttribute{
				Description:         "The full path of the FileSystem",
				MarkdownDescription: "The full path of the FileSystem",
				Computed:            true,
				Optional:            true,
				PlanModifiers:       []planmodifier.String{helper.UseStringStateUnlessChanged(path.Root("name"), path.Root("directory_path"))},
			},
			"directory_path": schema.StringAttribute{
				Description:         "FileSystem directory path.This specifies the path to the FileSystem(Namespace directory) which we are trying to manage. If no directory path is specified, [/ifs] would be taken by default.",
				MarkdownDescription: "FileSystem directory path.This specifies the path to the FileSystem(Namespace directory) which we are trying to manage. If no directory path is specified, [/ifs] would be taken by default.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("/ifs"),
			},
			"query_zone": schema.StringAttribute{
				Description:         "Specifies the zone that the object belongs to. Optional and will default to the default access zone if one is not set.",
				MarkdownDescription: "Specifies the zone that the object belongs to. Optional and will default to the default access zone if one is not set.",
				Optional:            true,
			},
			"type": schema.StringAttribute{
				Description:         "File System Resource type",
				MarkdownDescription: "File System Resource type",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"creation_time": schema.StringAttribute{
				Description:         "File System Resource Creation time",
				MarkdownDescription: "File System Resource Creation time",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"owner": schema.SingleNestedAttribute{
				Description:         "The owner of the Filesystem.(Update Supported) Only root can give a directory to another owner.",
				MarkdownDescription: "The owner of the Filesystem.(Update Supported) Only root can give a directory to another owner.",
				Required:            true,
				Attributes: map[string]schema.Attribute{
					"id": schema.StringAttribute{
						Description:         "Owner identifier",
						MarkdownDescription: "Owner identifier",
						Optional:            true,
						Computed:            true,
						// no plan modifier: an owner given by name follows that user, whose id may change in the same apply
						Validators: []validator.String{
							stringvalidator.RegexMatches(
								regexp.MustCompile(`^(UID|SID):`), "must start with 'UID:' or 'SID:'",
							),
						},
					},
					"name": schema.StringAttribute{
						Description:         "Owner name",
						MarkdownDescription: "Owner name",
						Optional:            true,
						Computed:            true,
						PlanModifiers:       []planmodifier.String{helper.UseStringStateUnlessChanged(path.Root("owner").AtName("id"), path.Root("owner").AtName("name"))},
						Validators: []validator.String{
							stringvalidator.LengthAtLeast(1),
							stringvalidator.AtLeastOneOf(path.MatchRelative().AtParent().AtName("id")),
						},
					},
					"type": schema.StringAttribute{
						Description:         "Owner type",
						MarkdownDescription: "Owner type",
						Optional:            true,
						Computed:            true,
						PlanModifiers:       []planmodifier.String{helper.UseStringStateUnlessChanged(path.Root("owner").AtName("id"), path.Root("owner").AtName("name"))},
						Validators: []validator.String{
							stringvalidator.OneOf("user"),
							stringvalidator.LengthAtLeast(1),
						},
					},
				},
			},
			"group": schema.SingleNestedAttribute{
				Description:         "The group of the Filesystem.(Update Supported) Only root can give a directory to another group the connected user is not a member of.",
				MarkdownDescription: "The group of the Filesystem.(Update Supported) Only root can give a directory to another group the connected user is not a member of.",
				Required:            true,
				Attributes: map[string]schema.Attribute{
					"id": schema.StringAttribute{
						Description:         "group identifier",
						MarkdownDescription: "group identifier",
						Optional:            true,
						Computed:            true,
						// no plan modifier: a group given by name follows that group, whose id may change in the same apply
						Validators: []validator.String{
							stringvalidator.RegexMatches(
								regexp.MustCompile(`^(GID|SID):`), "must start with 'GID:' or 'SID:'",
							),
						},
					},
					"name": schema.StringAttribute{
						Description:         "group name",
						MarkdownDescription: "group name",
						Optional:            true,
						Computed:            true,
						PlanModifiers:       []planmodifier.String{helper.UseStringStateUnlessChanged(path.Root("group").AtName("id"), path.Root("group").AtName("name"))},
						Validators: []validator.String{
							stringvalidator.LengthAtLeast(1),
							stringvalidator.AtLeastOneOf(path.MatchRelative().AtParent().AtName("id")),
						},
					},
					"type": schema.StringAttribute{
						Description:         "group type",
						MarkdownDescription: "group type",
						Optional:            true,
						Computed:            true,
						PlanModifiers:       []planmodifier.String{helper.UseStringStateUnlessChanged(path.Root("group").AtName("id"), path.Root("group").AtName("name"))},
						Validators: []validator.String{
							stringvalidator.OneOf("group"),
							stringvalidator.LengthAtLeast(1),
						},
					},
				},
			},
			"access_control": schema.StringAttribute{
				Description: `The ACL value for the directory. Users can either provide access rights input such as 'private_read' , 'private' ,
				'public_read', 'public_read_write', 'public' or permissions in POSIX format as '0550', '0770', '0775','0777' or 0700. The Default value is (0700).
				(Update Supported but Modification of ACL is only supported from POSIX to POSIX mode)`,
				MarkdownDescription: `The ACL value for the directory. Users can either provide access rights input such as 'private_read' , 'private' ,
				'public_read', 'public_read_write', 'public' or permissions in POSIX format as '0550', '0770', '0775','0777' or 0700. The Default value is (0700). 
				(Update Supported but Modification of ACL is only supported from POSIX to POSIX mode)`,
				Optional: true,
			},
			"authoritative": schema.StringAttribute{
				Description:         "If the directory has access rights set, then this field returns acl. Otherwise it returns mode.",
				MarkdownDescription: "If the directory has access rights set, then this field returns acl. Otherwise it returns mode.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{helper.UseStringStateUnlessChanged(path.Root("access_control"))},
			},
			"recursive": schema.BoolAttribute{
				Description:         "Creates intermediate folders recursively when set to true.",
				MarkdownDescription: "Creates intermediate folders recursively when set to true.",
				Computed:            true,
				Optional:            true,
				Default:             booldefault.StaticBool(true),
			},
			"overwrite": schema.BoolAttribute{
				Description:         "Deletes and replaces the existing user attributes and ACLs of the directory with user-specified attributes if set to true.",
				MarkdownDescription: "Deletes and replaces the existing user attributes and ACLs of the directory with user-specified attributes if set to true.",
				Computed:            true,
				Optional:            true,
				Default:             booldefault.StaticBool(false),
			},
			"snaprevert_domain": schema.BoolAttribute{
				Description: "Makes the directory the root of a SnapRevert domain, which powerscale_snapshot_restore needs to revert a snapshot of it. " +
					"OneFS recommends marking the directory while it is empty, at its creation: the DomainMark job then has nothing to walk. " +
					"It needs the SyncIQ service on. Setting it to false removes the domain; left out, the domain is not managed. " +
					"OneFS has no API to read SnapRevert domains back, so a change made outside Terraform is not detected " +
					"(on the cluster, isi_classic domain list --wide shows them). The domain follows the directory when it moves and goes away with it.",
				MarkdownDescription: "Makes the directory the root of a SnapRevert domain, which `powerscale_snapshot_restore` needs to revert a snapshot of it. " +
					"OneFS recommends marking the directory while it is empty, at its creation: the DomainMark job then has nothing to walk. " +
					"It needs the SyncIQ service on. Setting it to `false` removes the domain; left out, the domain is not managed. " +
					"OneFS has no API to read SnapRevert domains back, so a change made outside Terraform is not detected " +
					"(on the cluster, `isi_classic domain list --wide` shows them). The domain follows the directory when it moves and goes away with it.",
				Optional: true,
			},
			"mode": schema.StringAttribute{
				Description:         "Acl mode",
				MarkdownDescription: "Acl mode",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{helper.UseStringStateUnlessChanged(path.Root("access_control"))},
			},
		},
	}
}

// Configure configures the data source.
func (r *FileSystemResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	pscaleClient, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *http.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}
	r.client = pscaleClient
}

// Create creates the File system resource.
func (r *FileSystemResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Info(ctx, "Creating File System..")
	var plan models.FileSystemResource
	resp.Diagnostics = append(resp.Diagnostics, req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	dirPath := helper.GetDirectoryPath(plan.DirectoryPath.ValueString(), plan.Name.ValueString())

	// Resolve the owner and group before creating anything: an unknown identity must not leave a
	// directory behind.
	if _, err := helper.ResolveOwnerGroupIdentity(ctx, r.client, plan.Owner.ID.ValueString(),
		plan.Owner.Name.ValueString(), plan.QueryZone.ValueString(), helper.DefaultIfEmpty(plan.Owner.Type.ValueString(), "user")); err != nil {
		resp.Diagnostics.AddError("Error resolving owner identity for filesystem", helper.GetErrorString(err, ""))
		return
	}
	if _, err := helper.ResolveOwnerGroupIdentity(ctx, r.client, plan.Group.ID.ValueString(),
		plan.Group.Name.ValueString(), plan.QueryZone.ValueString(), helper.DefaultIfEmpty(plan.Group.Type.ValueString(), "group")); err != nil {
		resp.Diagnostics.AddError("Error resolving group identity for filesystem", helper.GetErrorString(err, ""))
		return
	}

	createReq := r.client.PscaleOpenAPIClient.NamespaceApi.CreateDirectory(ctx, dirPath)
	createReq = createReq.XIsiIfsTargetType("container")
	createReq = createReq.Overwrite(plan.Overwrite.ValueBool())
	createReq = createReq.Recursive(plan.Recursive.ValueBool())
	if !plan.AccessControl.IsNull() && (plan.AccessControl.ValueString() != "") {
		createReq = createReq.XIsiIfsAccessControl(plan.AccessControl.ValueString())
	}
	_, _, errCR := helper.ExecuteCreate(createReq)
	if errCR != nil {
		errStr := constants.CreateFileSystemErrorMsg + "with error: "
		message := helper.GetErrorString(errCR, errStr)
		resp.Diagnostics.AddError("Error creating File System", message)
		return
	}

	if err := helper.UpdateFileSystemOwnerAndGroup(ctx, r.client, dirPath, &plan, &models.FileSystemResource{}); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Error setting the File system Resource - %s", dirPath), helper.OwnerChangeError(dirPath, err))
		r.revertCreate(ctx, dirPath)
		return
	}

	// mark the directory while it is still empty, as OneFS recommends
	if plan.SnapRevertDomain.ValueBool() {
		if _, err := helper.MarkSnapRevertDomain(ctx, r.client, "/"+dirPath, nil); err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Error creating the SnapRevert domain on /%s", dirPath), err.Error())
			r.revertCreate(ctx, dirPath)
			return
		}
	}

	diags := r.readBack(ctx, dirPath, &plan)
	resp.Diagnostics.Append(diags...)
	if diags.HasError() {
		r.revertCreate(ctx, dirPath)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	tflog.Info(ctx, "Done with Create File System resource")
}

// revertCreate removes a directory this apply has just created, when the apply cannot complete.
func (r *FileSystemResource) revertCreate(ctx context.Context, dirPath string) {
	if err := helper.DeleteFileSystem(ctx, r.client, dirPath); err != nil {
		tflog.Error(ctx, fmt.Sprintf("Error deleting filesystem when reverting creation - %s", err.Error()))
	}
}

// readBack refreshes the model from the directory's metadata and ACL.
func (r *FileSystemResource) readBack(ctx context.Context, dirPath string, model *models.FileSystemResource) diag.Diagnostics {
	var diags diag.Diagnostics
	meta, err := helper.GetDirectoryMetadata(ctx, r.client, dirPath)
	if err != nil {
		diags.AddError("Error getting the metadata for the filesystem", helper.GetErrorString(err, constants.ReadFileSystemErrorMsg+"with error: "))
		return diags
	}
	acl, err := helper.GetDirectoryACL(ctx, r.client, dirPath, model.QueryZone.ValueString())
	if err != nil {
		diags.AddError("Error getting the acl for the filesystem", helper.GetErrorString(err, constants.ReadFileSystemErrorMsg+"with error: "))
		return diags
	}
	resolveUID, err := helper.ResolveOwnerGroupIdentity(ctx, r.client, model.Owner.ID.ValueString(),
		model.Owner.Name.ValueString(), model.QueryZone.ValueString(), helper.DefaultIfEmpty(model.Owner.Type.ValueString(), "user"))
	if err != nil {
		diags.AddError("Error resolving owner identity for filesystem", helper.GetErrorString(err, ""))
		return diags
	}
	resolveGID, err := helper.ResolveOwnerGroupIdentity(ctx, r.client, model.Group.ID.ValueString(),
		model.Group.Name.ValueString(), model.QueryZone.ValueString(), helper.DefaultIfEmpty(model.Group.Type.ValueString(), "group"))
	if err != nil {
		diags.AddError("Error resolving group identity for filesystem", helper.GetErrorString(err, ""))
		return diags
	}
	if d := helper.UpdateFileSystemResourceState(ctx, model, acl, meta, resolveUID, resolveGID); d.WarningsCount() > 0 {
		diags.Append(d...)
	}
	helper.FollowNamedOwnerAndGroup(ctx, r.client, model, acl)
	return diags
}

func (r *FileSystemResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	tflog.Info(ctx, "Read File System Resource..")
	var state models.FileSystemResource
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	dirPath := helper.GetDirectoryPath(state.DirectoryPath.ValueString(), state.Name.ValueString())
	if _, err := helper.GetDirectoryMetadata(ctx, r.client, dirPath); err != nil && helper.IsNotFound(err) {
		tflog.Info(ctx, fmt.Sprintf("Directory /%s is gone, removing it from the state", dirPath))
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(r.readBack(ctx, dirPath, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	tflog.Info(ctx, "Read File System Resource Complete.")
}

func (r *FileSystemResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	tflog.Info(ctx, "Deleting File System Resource..")
	var plan models.FileSystemResource

	// Read Terraform prior state plan into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &plan)...)

	if resp.Diagnostics.HasError() {
		return
	}
	dirPath := helper.GetDirectoryPath(plan.DirectoryPath.ValueString(), plan.Name.ValueString())
	if err := helper.DeleteFileSystem(ctx, r.client, dirPath); err != nil {
		resp.Diagnostics.AddError("Error Deleting filesystem", err.Error())
		return
	}
	tflog.Info(ctx, "Delete File system complete")
}

// Update updates the resource state.
func (r *FileSystemResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	tflog.Info(ctx, "Updating File System.")
	var plan models.FileSystemResource
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state models.FileSystemResource
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	planDirName := helper.GetDirectoryPath(plan.DirectoryPath.ValueString(), plan.Name.ValueString())
	stateDirName := helper.GetDirectoryPath(state.DirectoryPath.ValueString(), state.Name.ValueString())
	if planDirName != stateDirName {
		// OneFS moves the directory in place, contents included
		if err := helper.MoveFileSystem(ctx, r.client, stateDirName, planDirName); err != nil {
			resp.Diagnostics.AddError(constants.UpdateFileSystemErrorMsg, err.Error())
			return
		}
	}

	var updateErrs diag.Diagnostics
	if err := helper.UpdateFileSystemOwnerAndGroup(ctx, r.client, planDirName, &plan, &state); err != nil {
		updateErrs.AddError(fmt.Sprintf("Error updating the File system Resource - %s", planDirName), helper.OwnerChangeError(planDirName, err))
	}
	if err := helper.UpdateFileSystemAccessControl(ctx, r.client, planDirName, &plan, &state); err != nil {
		updateErrs.AddError(fmt.Sprintf("Error updating the File system Resource - %s", planDirName), err.Error())
	}
	switch {
	case plan.SnapRevertDomain.ValueBool() && !state.SnapRevertDomain.ValueBool():
		if _, err := helper.MarkSnapRevertDomain(ctx, r.client, "/"+planDirName, nil); err != nil {
			updateErrs.AddError(fmt.Sprintf("Error creating the SnapRevert domain on /%s", planDirName), err.Error())
			plan.SnapRevertDomain = state.SnapRevertDomain
		}
	case !plan.SnapRevertDomain.IsNull() && !plan.SnapRevertDomain.ValueBool() && state.SnapRevertDomain.ValueBool():
		if err := helper.DeleteSnapRevertDomain(ctx, r.client, "/"+planDirName); err != nil {
			updateErrs.AddError(fmt.Sprintf("Error removing the SnapRevert domain on /%s", planDirName), err.Error())
			plan.SnapRevertDomain = state.SnapRevertDomain
		}
	}

	// Record what the cluster now holds, also when part of the update failed (the directory may have
	// moved): the next plan then shows what is left to change.
	resp.Diagnostics.Append(r.readBack(ctx, planDirName, &plan)...)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	}
	resp.Diagnostics.Append(updateErrs...)
	tflog.Info(ctx, "Updating File System complete.")
}

func (r *FileSystemResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	tflog.Info(ctx, "Importing File System resource")
	var state models.FileSystemResource
	var id = req.ID
	// Get metadata
	meta, err := helper.GetDirectoryMetadata(ctx, r.client, id)
	if err != nil {
		errStr := constants.ReadFileSystemErrorMsg + "with error: "
		message := helper.GetErrorString(err, errStr)
		resp.Diagnostics.AddError("Error getting the metadata for the filesystem", message)
		return
	}

	// GetAcl - use empty zone for import as the zone is not known at import time
	acl, err := helper.GetDirectoryACL(ctx, r.client, id, "")
	if err != nil {
		errStr := constants.ReadFileSystemErrorMsg + "with error: "
		message := helper.GetErrorString(err, errStr)
		resp.Diagnostics.AddError("Error getting the acl for the filesystem", message)
		return
	}

	// copy to model
	helper.UpdateFileSystemResourceImportState(ctx, id, &state, acl, meta)

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	tflog.Info(ctx, "Done with Import File System resource")
}
