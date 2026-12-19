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
	"regexp"

	"terraform-provider-powerscale/client"
	"terraform-provider-powerscale/powerscale/helper"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &CertificateStoreResource{}
	_ resource.ResourceWithConfigure   = &CertificateStoreResource{}
	_ resource.ResourceWithImportState = &CertificateStoreResource{}
	_ resource.ResourceWithModifyPlan  = &CertificateStoreResource{}
)

// CertificateStoreResource manages one certificate of a OneFS certificate store: imported once from files on the
// cluster, then only its name and description change.
type CertificateStoreResource struct {
	client   *client.Client
	store    helper.CertificateStore
	typeName string
	// withKey: the store keeps a private key with the certificate (server certificates).
	withKey bool
	summary string
}

// NewSyncIQServerCertificateResource is the certificate this cluster presents to its SyncIQ peers.
func NewSyncIQServerCertificateResource() resource.Resource {
	return &CertificateStoreResource{
		store: helper.SyncIQServerCertificates, typeName: "_synciq_server_certificate", withKey: true,
		summary: "Manages a SyncIQ server certificate: the identity certificate and private key this cluster presents " +
			"to its SyncIQ peers (`isi sync certificates server import`). Select it as the cluster certificate with " +
			"`cluster_certificate_id` of `powerscale_synciq_global_settings`; the peer cluster lists it with " +
			"`powerscale_synciq_peer_certificate` and trusts its issuer with `powerscale_certificate_authority`. " +
			"The files must already be on the cluster file system (for instance through a `file` provisioner, as in the " +
			"example). OneFS keeps a copy: the files can be removed once the certificate is installed. To rotate the " +
			"certificate, point `path` and `key_path` to the new files: the resource is replaced.",
	}
}

// NewCertificateAuthorityResource is a trusted certificate authority of the cluster.
func NewCertificateAuthorityResource() resource.Resource {
	return &CertificateStoreResource{
		store: helper.CertificateAuthorities, typeName: "_certificate_authority",
		summary: "Manages a certificate authority trusted by the cluster (`isi certificate authority import`), " +
			"for instance the authority that issued the SyncIQ server certificate of a peer cluster. " +
			"The file must already be on the cluster file system. To replace the authority, point `path` to the " +
			"new file: the resource is replaced.",
	}
}

type certificateStoreModel struct {
	ID          types.String `tfsdk:"id"`
	Path        types.String `tfsdk:"path"`
	KeyPath     types.String `tfsdk:"key_path"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Status      types.String `tfsdk:"status"`
	Subject     types.String `tfsdk:"subject"`
	Issuer      types.String `tfsdk:"issuer"`
	NotAfter    types.Int64  `tfsdk:"not_after"`
}

// Metadata describes the resource arguments.
func (r *CertificateStoreResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + r.typeName
}

// Schema describes the resource arguments.
func (r *CertificateStoreResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	keep := []planmodifier.String{stringplanmodifier.UseStateForUnknown()}
	computed := func(desc string) schema.StringAttribute {
		return schema.StringAttribute{Description: desc, MarkdownDescription: desc, Computed: true, PlanModifiers: keep}
	}
	attrs := map[string]schema.Attribute{
		"id": computed("Identifier OneFS gives to the certificate (its SHA256 fingerprint)."),
		"path": schema.StringAttribute{
			Description: "Path, on the cluster file system, of the PEM certificate file to install. Needed to create " +
				"the resource, then a new path replaces it. Not read back: it is empty after an import.",
			MarkdownDescription: "Path, on the cluster file system, of the PEM certificate file to install. Needed to create " +
				"the resource, then a new path replaces it. Not read back: it is empty after an import.",
			Optional:      true,
			Validators:    []validator.String{stringvalidator.RegexMatches(regexp.MustCompile(`^/ifs/`), "must be a path under /ifs")},
			PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIf(helper.ChangedSinceCreate, "A new file replaces the certificate.", "A new file replaces the certificate.")},
		},
		"name": schema.StringAttribute{
			Description: "Name of the certificate. Can be changed in place.", MarkdownDescription: "Name of the certificate. Can be changed in place.",
			Optional: true, Computed: true, PlanModifiers: keep,
			Validators: []validator.String{
				stringvalidator.RegexMatches(regexp.MustCompile(`^[a-zA-Z0-9_-]*$`), "only letters, digits, hyphens and underscores"),
				stringvalidator.LengthAtMost(128),
			},
		},
		"description": schema.StringAttribute{
			Description: "Description of the certificate.", MarkdownDescription: "Description of the certificate.",
			Optional: true, Computed: true, PlanModifiers: keep,
			Validators: []validator.String{stringvalidator.LengthAtMost(2048)},
		},
		"status":  computed("Status OneFS gives to the certificate: valid, invalid, expired or expiring."),
		"subject": computed("Subject of the certificate."),
		"issuer":  computed("Issuer of the certificate."),
		"not_after": schema.Int64Attribute{
			Description:         "End of validity of the certificate, as a UNIX epoch.",
			MarkdownDescription: "End of validity of the certificate, as a UNIX epoch.",
			Computed:            true, PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
		},
	}
	if r.withKey {
		attrs["key_path"] = schema.StringAttribute{
			Description: "Path, on the cluster file system, of the PEM private key of the certificate. Needed to create " +
				"the resource, then a new path replaces it. Not read back: it is empty after an import.",
			MarkdownDescription: "Path, on the cluster file system, of the PEM private key of the certificate. Needed to create " +
				"the resource, then a new path replaces it. Not read back: it is empty after an import.",
			Optional:      true,
			Validators:    []validator.String{stringvalidator.RegexMatches(regexp.MustCompile(`^/ifs/`), "must be a path under /ifs")},
			PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIf(helper.ChangedSinceCreate, "A new key file replaces the certificate.", "A new key file replaces the certificate.")},
		}
		attrs["key_password_wo"] = schema.StringAttribute{
			Description: "Password of the private key, when the key file is encrypted. Write-only: only sent when " +
				"the certificate is installed, never stored (requires Terraform 1.11 or later).",
			MarkdownDescription: "Password of the private key, when the key file is encrypted. Write-only: only sent when " +
				"the certificate is installed, never stored (requires Terraform 1.11 or later).",
			Optional: true, Sensitive: true, WriteOnly: true,
		}
	}
	resp.Schema = schema.Schema{Description: r.summary, MarkdownDescription: r.summary, Attributes: attrs}
}

// Configure gets the client.
func (r *CertificateStoreResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *CertificateStoreResource) get(ctx context.Context, m *certificateStoreModel) (bool, diag.Diagnostics) {
	var dgs diag.Diagnostics
	info, err := r.store.Get(ctx, r.client, m.ID.ValueString())
	if err != nil {
		if helper.IsNotFound(err) {
			return false, nil
		}
		dgs.AddError("Error reading the "+r.store.Kind, err.Error())
		return false, dgs
	}
	m.ID = types.StringValue(info.ID)
	m.Name = types.StringValue(info.Name)
	m.Description = types.StringValue(info.Description)
	m.Status = types.StringValue(info.Status)
	m.Subject = types.StringValue(info.Subject)
	m.Issuer = types.StringValue(info.Issuer)
	m.NotAfter = types.Int64Value(info.NotAfter)
	return true, nil
}

func (r *CertificateStoreResource) model(ctx context.Context, get func(context.Context, path.Path, any) diag.Diagnostics) (certificateStoreModel, diag.Diagnostics) {
	var m certificateStoreModel
	var dgs diag.Diagnostics
	for p, dst := range map[string]any{"id": &m.ID, "path": &m.Path, "name": &m.Name, "description": &m.Description,
		"status": &m.Status, "subject": &m.Subject, "issuer": &m.Issuer, "not_after": &m.NotAfter} {
		dgs.Append(get(ctx, path.Root(p), dst)...)
	}
	if r.withKey {
		dgs.Append(get(ctx, path.Root("key_path"), &m.KeyPath)...)
	} else {
		m.KeyPath = types.StringNull()
	}
	return m, dgs
}

func (r *CertificateStoreResource) save(ctx context.Context, set func(context.Context, path.Path, any) diag.Diagnostics, m certificateStoreModel) diag.Diagnostics {
	var dgs diag.Diagnostics
	values := map[string]attr.Value{"id": m.ID, "path": m.Path, "name": m.Name, "description": m.Description,
		"status": m.Status, "subject": m.Subject, "issuer": m.Issuer, "not_after": m.NotAfter}
	if r.withKey {
		values["key_path"] = m.KeyPath
	}
	for p, v := range values {
		dgs.Append(set(ctx, path.Root(p), v)...)
	}
	return dgs
}

// Create installs the certificate.
func (r *CertificateStoreResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	plan, dgs := r.model(ctx, req.Plan.GetAttribute)
	resp.Diagnostics.Append(dgs...)
	if resp.Diagnostics.HasError() {
		return
	}
	in := helper.CertificateImport{Path: plan.Path.ValueString(), KeyPath: plan.KeyPath.ValueString(),
		Name: helper.KnownStringPointer(plan.Name), Description: helper.KnownStringPointer(plan.Description)}
	if r.withKey {
		pw, d := helper.WriteOnlyString(ctx, req.Config, path.Root("key_password_wo"), true)
		resp.Diagnostics.Append(d...)
		in.KeyPassword = pw
	}
	id, err := r.store.Create(ctx, r.client, in)
	if err != nil {
		resp.Diagnostics.AddError("Error installing the "+r.store.Kind, err.Error())
		return
	}
	plan.ID = types.StringValue(id)
	found, d := r.get(ctx, &plan)
	resp.Diagnostics.Append(d...)
	if !found && !resp.Diagnostics.HasError() {
		resp.Diagnostics.AddError("Error installing the "+r.store.Kind, "OneFS does not return the certificate it just installed: "+id)
	}
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(r.save(ctx, resp.State.SetAttribute, plan)...)
}

// Read refreshes the state; a certificate removed out of band is removed from the state.
func (r *CertificateStoreResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	state, dgs := r.model(ctx, req.State.GetAttribute)
	resp.Diagnostics.Append(dgs...)
	if resp.Diagnostics.HasError() {
		return
	}
	found, d := r.get(ctx, &state)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(r.save(ctx, resp.State.SetAttribute, state)...)
}

// Update changes the name and the description: everything else replaces the resource.
func (r *CertificateStoreResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	plan, dgs := r.model(ctx, req.Plan.GetAttribute)
	resp.Diagnostics.Append(dgs...)
	state, dgs := r.model(ctx, req.State.GetAttribute)
	resp.Diagnostics.Append(dgs...)
	if resp.Diagnostics.HasError() {
		return
	}
	var name, desc *string
	if helper.Changed(state.Name, plan.Name) {
		name = helper.KnownStringPointer(plan.Name)
	}
	if helper.Changed(state.Description, plan.Description) {
		desc = helper.KnownStringPointer(plan.Description)
	}
	if name != nil || desc != nil {
		if err := r.store.Update(ctx, r.client, state.ID.ValueString(), name, desc); err != nil {
			resp.Diagnostics.AddError("Error updating the "+r.store.Kind, err.Error())
			return
		}
	}
	plan.ID = state.ID
	found, d := r.get(ctx, &plan)
	resp.Diagnostics.Append(d...)
	if !found && !resp.Diagnostics.HasError() {
		resp.Diagnostics.AddError("Error updating the "+r.store.Kind, "the certificate is gone: "+state.ID.ValueString())
	}
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(r.save(ctx, resp.State.SetAttribute, plan)...)
}

// Delete removes the certificate from the store; one already gone is fine.
func (r *CertificateStoreResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var id types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &id)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.store.Delete(ctx, r.client, id.ValueString()); err != nil && !helper.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting the "+r.store.Kind, err.Error())
	}
}

// ImportState imports a certificate by name or by id; the file paths stay empty (OneFS does not keep them).
func (r *CertificateStoreResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	info, err := r.store.FindByName(ctx, r.client, req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Error listing the "+r.store.Kinds, err.Error())
		return
	}
	id := req.ID
	if info != nil {
		id = info.ID
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}

// ModifyPlan refuses a creation without the files to install.
func (r *CertificateStoreResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if r.withKey {
		requireOnCreate(ctx, req, resp, r.store.Kind, "path", "key_path")
		return
	}
	requireOnCreate(ctx, req, resp, r.store.Kind, "path")
}
