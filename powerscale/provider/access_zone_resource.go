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
	"math"
	"strings"
	"terraform-provider-powerscale/client"
	"terraform-provider-powerscale/powerscale/constants"
	"terraform-provider-powerscale/powerscale/helper"
	"terraform-provider-powerscale/powerscale/models"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &AccessZoneResource{}
var _ resource.ResourceWithImportState = &AccessZoneResource{}

// NewAccessZoneResource creates a new resource.
func NewAccessZoneResource() resource.Resource {
	return &AccessZoneResource{}
}

// AccessZoneResource defines the resource implementation.
type AccessZoneResource struct {
	client *client.Client
}

// Metadata describes the resource arguments.
func (r *AccessZoneResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_accesszone"
}

// Schema describes the resource arguments.
func (r *AccessZoneResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: "This resource is used to manage the Access Zone entity of PowerScale Array. We can Create, Update and Delete the Access Zone using this resource. We can also import an existing Access Zone from PowerScale array. PowerScale access zones allow you to isolate data and control who can access data in each zone." +
			" Destroying a zone leaves its base directory and the home directories OneFS created for its local users: OneFS never deletes data. OneFS refuses to move the base path while the local provider home directory template (`/ifs/<zone>/home/%U` by default) points under the old one.",
		Description: "This resource is used to manage the Access Zone entity of PowerScale Array. We can Create, Update and Delete the Access Zone using this resource. We can also import an existing Access Zone from PowerScale array. PowerScale access zones allow you to isolate data and control who can access data in each zone." +
			" Destroying a zone leaves its base directory and the home directories OneFS created for its local users: OneFS never deletes data. OneFS refuses to move the base path while the local provider home directory template (`/ifs/<zone>/home/%U` by default) points under the old one.",

		Attributes: map[string]schema.Attribute{
			"alternate_system_provider": schema.StringAttribute{
				Description:         "Specifies an alternate system provider.",
				MarkdownDescription: "Specifies an alternate system provider.",
				Computed:            true,
			},
			"custom_auth_providers": schema.ListAttribute{
				Description:         "An optional parameter which adds new auth_providers to the access zone. A provider name should be of the form '[provider-type:]provider-name', the provider-type defaults to 'lsa-local-provider'. OneFS creates the zone's own local provider (lsa-local-provider:<zone name>) with the zone and adds it after the listed ones; list it to choose its position.",
				MarkdownDescription: "An optional parameter which adds new auth_providers to the access zone. A provider name should be of the form '[provider-type:]provider-name', the provider-type defaults to 'lsa-local-provider'. OneFS creates the zone's own local provider (`lsa-local-provider:<zone name>`) with the zone and adds it after the listed ones; list it to choose its position.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             listdefault.StaticValue(basetypes.NewListNull(types.StringType)),
			},
			"auth_providers": schema.ListAttribute{
				Description:         "Specifies the list of authentication providers available on this access zone.",
				MarkdownDescription: "Specifies the list of authentication providers available on this access zone.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"cache_entry_expiry": schema.Int64Attribute{
				Description:         "Specifies amount of time in seconds to cache a user/group. Leave unset to keep the value on the cluster.",
				MarkdownDescription: "Specifies amount of time in seconds to cache a user/group. Leave unset to keep the value on the cluster.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
				Validators:          []validator.Int64{int64validator.Between(0, math.MaxInt32)},
			},
			"quota_zone_aware": schema.BoolAttribute{
				Description:         "Zone administrators manage the quotas within the zone, and the quotas of the zone are kept apart from those of the other zones. OneFS 9.16 and later; null on earlier releases. Defaults to the cluster setting (isi cluster config --zone-aware-default), false out of the box.",
				MarkdownDescription: "Zone administrators manage the quotas within the zone, and the quotas of the zone are kept apart from those of the other zones. OneFS 9.16 and later; null on earlier releases. Defaults to the cluster setting (`isi cluster config modify --zone-aware-default`), `false` out of the box.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"snapshot_zone_aware": schema.BoolAttribute{
				Description:         "Zone administrators manage the snapshots within the zone, and the snapshots of the zone are kept apart from those of the other zones. OneFS 9.16 and later; null on earlier releases. Defaults to the cluster setting (isi cluster config --zone-aware-default), false out of the box.",
				MarkdownDescription: "Zone administrators manage the snapshots within the zone, and the snapshots of the zone are kept apart from those of the other zones. OneFS 9.16 and later; null on earlier releases. Defaults to the cluster setting (`isi cluster config modify --zone-aware-default`), `false` out of the box.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"create_path": schema.BoolAttribute{
				Description:         "Create the base directory (path) when it does not exist. Defaults to false, as in OneFS: the directory must then exist. Sent with a path change too; not read back from OneFS.",
				MarkdownDescription: "Create the base directory (`path`) when it does not exist. Defaults to `false`, as in OneFS: the directory must then exist. Sent with a path change too; not read back from OneFS.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"force_overlap": schema.BoolAttribute{
				Description:         "Accept a base path that overlaps the base path of another zone. Defaults to false: OneFS then refuses an overlapping path. Sent with a create or a path change; not read back from OneFS.",
				MarkdownDescription: "Accept a base path that overlaps the base path of another zone. Defaults to `false`: OneFS then refuses an overlapping path. Sent with a create or a path change; not read back from OneFS.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"groupnet": schema.StringAttribute{
				Description:         "Groupnet identifier. OneFS cannot move a zone to another groupnet: changing it replaces the zone.",
				MarkdownDescription: "Groupnet identifier. OneFS cannot move a zone to another groupnet: changing it replaces the zone.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"home_directory_umask": schema.Int64Attribute{
				Description:         "Specifies the permissions removed from automatically created user home directories (umask), as the decimal value of the octal mask: 63 is 077, 18 is 022. OneFS accepts 0 to 511 (777). Leave unset to keep the value on the cluster.",
				MarkdownDescription: "Specifies the permissions removed from automatically created user home directories (umask), as the decimal value of the octal mask: 63 is 077, 18 is 022. OneFS accepts 0 to 511 (777). Leave unset to keep the value on the cluster.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
				Validators:          []validator.Int64{int64validator.Between(0, 511)},
			},
			"id": schema.StringAttribute{
				Description:         "Specifies the system-assigned ID for the access zone. This value is returned when an access zone is created through the POST method",
				MarkdownDescription: "Specifies the system-assigned ID for the access zone. This value is returned when an access zone is created through the POST method",
				Computed:            true,
			},
			"ifs_restricted": schema.ListNestedAttribute{
				Description:         "Specifies a list of users and groups that have read and write access to /ifs. Give each one by id (for example UID:0), or by name and type, resolved in this zone; OneFS fills in the rest. An empty list removes every entry. Leave unset to keep the value on the cluster.",
				MarkdownDescription: "Specifies a list of users and groups that have read and write access to /ifs. Give each one by `id` (for example `UID:0`), or by `name` and `type`, resolved in this zone; OneFS fills in the rest. An empty list removes every entry. Leave unset to keep the value on the cluster.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.List{listplanmodifier.UseStateForUnknown()},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description:         "Specifies the serialized form of a persona, which can be 'UID:0', 'USER:name', 'GID:0', 'GROUP:wheel', or 'SID:S-1-1'.",
							MarkdownDescription: "Specifies the serialized form of a persona, which can be 'UID:0', 'USER:name', 'GID:0', 'GROUP:wheel', or 'SID:S-1-1'.",
							Optional:            true,
							Computed:            true,
						},
						"name": schema.StringAttribute{
							Description:         "Specifies the persona name, which must be combined with a type.",
							MarkdownDescription: "Specifies the persona name, which must be combined with a type.",
							Optional:            true,
							Computed:            true,
						},
						"type": schema.StringAttribute{
							Description:         "Specifies the type of persona, which must be combined with a name.",
							MarkdownDescription: "Specifies the type of persona, which must be combined with a name.",
							Optional:            true,
							Computed:            true,
						},
					},
				},
			},
			"map_untrusted": schema.StringAttribute{
				Description:         "Maps untrusted domains to this NetBIOS domain during authentication; \"\" for none. Leave unset to keep the value on the cluster.",
				MarkdownDescription: "Maps untrusted domains to this NetBIOS domain during authentication; \"\" for none. Leave unset to keep the value on the cluster.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Description:         "Specifies the access zone name.",
				MarkdownDescription: "Specifies the access zone name.",
				Required:            true,
			},
			"negative_cache_entry_expiry": schema.Int64Attribute{
				Description:         "Specifies number of seconds the negative cache entry is valid. Leave unset to keep the value on the cluster.",
				MarkdownDescription: "Specifies number of seconds the negative cache entry is valid. Leave unset to keep the value on the cluster.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
				Validators:          []validator.Int64{int64validator.Between(0, math.MaxInt32)},
			},
			"netbios_name": schema.StringAttribute{
				Description:         "Specifies the NetBIOS name; \"\" for none. Leave unset to keep the value on the cluster.",
				MarkdownDescription: "Specifies the NetBIOS name; \"\" for none. Leave unset to keep the value on the cluster.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"path": schema.StringAttribute{
				Description:         "Specifies the access zone base directory path.",
				MarkdownDescription: "Specifies the access zone base directory path.",
				Required:            true,
			},
			"skeleton_directory": schema.StringAttribute{
				Description:         "Specifies the skeleton directory that is used for user home directories. Leave unset to keep the value on the cluster.",
				MarkdownDescription: "Specifies the skeleton directory that is used for user home directories. Leave unset to keep the value on the cluster.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"system": schema.BoolAttribute{
				Description:         "True if the access zone is built-in.",
				MarkdownDescription: "True if the access zone is built-in.",
				Computed:            true,
			},
			"system_provider": schema.StringAttribute{
				Description:         "Specifies the system provider for the access zone.",
				MarkdownDescription: "Specifies the system provider for the access zone.",
				Computed:            true,
			},
			"user_mapping_rules": schema.ListAttribute{
				Description:         "Specifies the current ID mapping rules.",
				MarkdownDescription: "Specifies the current ID mapping rules.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"zone_id": schema.Int64Attribute{
				Description:         "Specifies the access zone ID on the system.",
				MarkdownDescription: "Specifies the access zone ID on the system.",
				Computed:            true,
			},
		},
	}
}

// Configure configures the resource.
func (r *AccessZoneResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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
func (r *AccessZoneResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Info(ctx, "creating access zone")
	var plan *models.AccessZoneResourceModel
	var authProv []string
	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)

	if resp.Diagnostics.HasError() {

		return
	}

	resp.Diagnostics.Append(plan.CustomAuthProviders.ElementsAs(ctx, &authProv, false)...)
	if resp.Diagnostics.HasError() {
		return
	}
	for i, v := range authProv {
		if !strings.Contains(v, ":") {
			authProv[i] = "lsa-local-provider:" + v
		}
	}
	// OneFS creates the zone's own local provider with the zone and refuses it in the create request (404):
	// leave it out, then set the configured order once the zone exists.
	ownLocal := "lsa-local-provider:" + plan.Name.ValueString()
	createProv := make([]string, 0, len(authProv))
	for _, v := range authProv {
		if v != ownLocal {
			createProv = append(createProv, v)
		}
	}

	err := helper.CreateAccessZones(ctx, r.client, createProv, plan)
	if err != nil {
		errStr := constants.CreateAccessZoneErrorMsg + "with error: "
		message := helper.GetErrorString(err, errStr)
		resp.Diagnostics.AddError(
			"Error creating access zone",
			message,
		)
		return
	}
	if len(createProv) != len(authProv) {
		_, err = r.client.PscaleOpenAPIClient.ZonesApi.UpdateZonesv3Zone(ctx, plan.Name.ValueString()).
			V3Zone(powerscale.V3ZoneExtendedExtended{AuthProviders: authProv}).Execute()
		if err != nil {
			errStr := constants.UpdateAccessZoneErrorMsg + "with error: "
			resp.Diagnostics.AddError("Error setting the access zone auth providers", helper.GetErrorString(err, errStr))
			// the zone exists: keep it in the state so that the next apply fixes the providers
		}
	}

	zoneParam, err := helper.GetAllAccessZones(ctx, r.client)
	if err != nil {
		errStr := constants.ReadAccessZoneErrorMsg + "with error: "
		message := helper.GetErrorString(err, errStr)
		resp.Diagnostics.AddError(
			"Error reading access zone",
			message,
		)
		return
	}

	state, err := helper.GetSpecificZone(ctx, plan.Name.ValueString(), zoneParam.Zones)

	if err != nil {
		resp.Diagnostics.AddError("Error reading access zone", err.Error())
		return
	}
	state.CustomAuthProviders = plan.CustomAuthProviders
	if resp.Diagnostics.HasError() {
		// providers not applied: record what OneFS has, the next plan shows the difference
		state.CustomAuthProviders = state.AuthProviders
	}
	state.CreatePath, state.ForceOverlap = plan.CreatePath, plan.ForceOverlap
	if !resp.Diagnostics.HasError() {
		// the zone exists: a failure here keeps it in the state, with what OneFS has
		resp.Diagnostics.Append(helper.SetZoneAwareness(ctx, r.client, state.Name.ValueString(), plan, nil)...)
	}
	resp.Diagnostics.Append(helper.ReadZoneAwareness(ctx, r.client, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Read reads the resource state.
func (r *AccessZoneResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	tflog.Info(ctx, "reading access zone")
	var plan *models.AccessZoneResourceModel

	// Read Terraform prior state plan into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &plan)...)

	if resp.Diagnostics.HasError() {
		return
	}

	result, err := helper.GetAllAccessZones(ctx, r.client)
	if err != nil {
		errStr := constants.ReadAccessZoneErrorMsg + "with error: "
		message := helper.GetErrorString(err, errStr)
		resp.Diagnostics.AddError(
			"Error reading access zone",
			message,
		)
		return
	}

	if !helper.ZoneExists(plan.Name.ValueString(), result.Zones) {
		tflog.Info(ctx, "access zone not found on the cluster, removing it from the state")
		resp.State.RemoveResource(ctx)
		return
	}
	state, err := helper.GetSpecificZone(ctx, plan.Name.ValueString(), result.Zones)

	if err != nil {
		resp.Diagnostics.AddError("Error reading access zone", err.Error())
		return
	}

	customAuthProviders := helper.ExtractCustomAuthForInput(ctx, state, *plan)
	state.CustomAuthProviders = customAuthProviders
	// Request options OneFS does not return: keep them (false for a state written before they existed).
	state.CreatePath, state.ForceOverlap = keepRequestOption(plan.CreatePath), keepRequestOption(plan.ForceOverlap)
	resp.Diagnostics.Append(helper.ReadZoneAwareness(ctx, r.client, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Save updated plan into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update updates the resource state Path, Name, AuthProviders.
func (r *AccessZoneResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	tflog.Info(ctx, "updating access zone")
	var plan *models.AccessZoneResourceModel
	var state *models.AccessZoneResourceModel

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
	// Populate the Edit Parameters
	editValues := powerscale.V3ZoneExtendedExtended{}
	if state.Path != plan.Path {
		editValues.Path = plan.Path.ValueStringPointer()
		editValues.CreatePath = helper.KnownBoolPointer(plan.CreatePath)
		editValues.ForceOverlap = helper.KnownBoolPointer(plan.ForceOverlap)
	}
	if state.Name != plan.Name {
		editValues.Name = plan.Name.ValueStringPointer()
	}
	settings, diags := helper.ZoneSettings(ctx, plan, state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	editValues.HomeDirectoryUmask = settings.HomeDirectoryUmask
	editValues.SkeletonDirectory = settings.SkeletonDirectory
	editValues.CacheEntryExpiry = settings.CacheEntryExpiry
	editValues.NegativeCacheEntryExpiry = settings.NegativeCacheEntryExpiry
	editValues.MapUntrusted = settings.MapUntrusted
	editValues.NetbiosName = settings.NetbiosName
	editValues.IfsRestricted = settings.IfsRestricted
	if !state.CustomAuthProviders.Equal(plan.CustomAuthProviders) {
		resp.Diagnostics.Append(plan.CustomAuthProviders.ElementsAs(ctx, &editValues.AuthProviders, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for i, v := range editValues.AuthProviders {
			if !strings.Contains(v, ":") {
				editValues.AuthProviders[i] = "lsa-local-provider:" + strings.Trim(v, " ")
			}
		}
	}
	// OneFS renames the zone's local provider with the zone, but checks the providers of the same request
	// against the current names: rename first, then set the providers on the renamed zone.
	zoneID := state.ID.ValueString()
	var providers []string
	if editValues.Name != nil && editValues.AuthProviders != nil {
		providers, editValues.AuthProviders = editValues.AuthProviders, nil
	}
	editParam := r.client.PscaleOpenAPIClient.ZonesApi.UpdateZonesv3Zone(ctx, zoneID)
	editParam = editParam.V3Zone(editValues)

	_, err := editParam.Execute()
	providersFailed := false
	if err == nil && providers != nil {
		zoneID = *editValues.Name
		_, err = r.client.PscaleOpenAPIClient.ZonesApi.UpdateZonesv3Zone(ctx, zoneID).
			V3Zone(powerscale.V3ZoneExtendedExtended{AuthProviders: providers}).Execute()
		providersFailed = err != nil
	}
	if err != nil {
		errStr := constants.UpdateAccessZoneErrorMsg + "with error: "
		message := helper.GetErrorString(err, errStr)
		resp.Diagnostics.AddError(
			"Error editing access zone",
			message,
		)
		if !providersFailed {
			return
		}
		// renamed but providers not applied: record the zone under its new name below
	}
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(helper.SetZoneAwareness(ctx, r.client, plan.Name.ValueString(), plan, state)...)
	}

	result, err := helper.GetAllAccessZones(ctx, r.client)
	if err != nil {
		errStr := constants.ReadAccessZoneErrorMsg + "with error: "
		message := helper.GetErrorString(err, errStr)
		resp.Diagnostics.AddError(
			"Error reading access zone",
			message,
		)
		return
	}

	finalState, err := helper.GetSpecificZone(ctx, plan.Name.ValueString(), result.Zones)
	if err != nil {
		resp.Diagnostics.AddError("Error reading access zone", err.Error())
		return
	}
	finalState.CustomAuthProviders = plan.CustomAuthProviders
	if providersFailed {
		finalState.CustomAuthProviders = finalState.AuthProviders
	}
	finalState.CreatePath, finalState.ForceOverlap = plan.CreatePath, plan.ForceOverlap
	resp.Diagnostics.Append(helper.ReadZoneAwareness(ctx, r.client, &finalState)...)
	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &finalState)...)
}

// Delete deletes the resource.
func (r *AccessZoneResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	tflog.Info(ctx, "deleting access zone")
	var data *models.AccessZoneResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}
	deleteParam := r.client.PscaleOpenAPIClient.ZonesApi.DeleteZonesv3Zone(ctx, data.ID.ValueString())
	_, err := deleteParam.Execute()
	if err != nil && !helper.IsNotFound(err) {
		errStr := constants.DeleteAccessZoneErrorMsg + "with error: "
		message := helper.GetErrorString(err, errStr)
		resp.Diagnostics.AddError(
			"Error deleting access zone",
			message,
		)
	}
}

// ImportState imports the resource state.
func (r *AccessZoneResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	tflog.Info(ctx, "importing access zone")
	id := req.ID
	result, err := helper.GetAllAccessZones(ctx, r.client)
	if err != nil {
		errStr := constants.ReadAccessZoneErrorMsg + "with error: "
		message := helper.GetErrorString(err, errStr)
		resp.Diagnostics.AddError(
			"Error reading access zone",
			message,
		)
		return
	}
	state, err := helper.GetSpecificZone(ctx, id, result.Zones)
	if err != nil {
		resp.Diagnostics.AddError("Error reading access zone", err.Error())
		return
	}
	state.CustomAuthProviders = state.AuthProviders
	// Request options OneFS does not return: an imported zone starts with the defaults.
	state.CreatePath, state.ForceOverlap = types.BoolValue(false), types.BoolValue(false)
	resp.Diagnostics.Append(helper.ReadZoneAwareness(ctx, r.client, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// keepRequestOption keeps a request-only option from the prior state, false when the state predates it.
func keepRequestOption(prior types.Bool) types.Bool {
	if prior.IsNull() || prior.IsUnknown() {
		return types.BoolValue(false)
	}
	return prior
}
