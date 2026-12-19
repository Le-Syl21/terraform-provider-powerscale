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
	"net/http"
	"terraform-provider-powerscale/client"
	"terraform-provider-powerscale/powerscale/helper"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ action.ActionWithConfigure = &SyncIQTargetBreakAction{}
	_ action.ActionWithConfigure = &SyncIQPolicyResetAction{}
)

// syncIQActionTimeout bounds the wait for OneFS to finish what an action started.
const syncIQActionTimeout = 2 * time.Minute

// configureActionClient reads the provider client handed to an action.
func configureActionClient(req action.ConfigureRequest, resp *action.ConfigureResponse) *client.Client {
	if req.ProviderData == nil {
		return nil
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Action Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData))
	}
	return c
}

// NewSyncIQTargetBreakAction creates the action that breaks a SyncIQ association on the target cluster.
func NewSyncIQTargetBreakAction() action.Action {
	return &SyncIQTargetBreakAction{}
}

// SyncIQTargetBreakAction breaks a SyncIQ association on the target cluster (isi sync target break).
type SyncIQTargetBreakAction struct {
	client *client.Client
}

type syncIQTargetBreakModel struct {
	Policy types.String `tfsdk:"policy"`
	Force  types.Bool   `tfsdk:"force"`
}

// Metadata returns the action type name.
func (a *SyncIQTargetBreakAction) Metadata(_ context.Context, req action.MetadataRequest, resp *action.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_synciq_target_break"
}

// Schema describes the action arguments.
func (a *SyncIQTargetBreakAction) Schema(_ context.Context, _ action.SchemaRequest, resp *action.SchemaResponse) {
	const desc = "Breaks the association between a SyncIQ policy and this cluster, its target " +
		"(`isi sync target break`): the target directory is no longer protected by the policy. " +
		"The source policy cannot run again until it is reset (see `powerscale_synciq_policy_reset`), and its next run is a full or differential replication. " +
		"Dell recommends breaking an association only when the source cluster is gone for good. " +
		"Configure the provider of this action on the **target** cluster. Requires Terraform 1.14 or later."
	resp.Schema = schema.Schema{
		Description:         desc,
		MarkdownDescription: desc,
		Attributes: map[string]schema.Attribute{
			"policy": schema.StringAttribute{
				Description:         "Name or ID of the policy whose association is broken, as listed by the powerscale_synciq_target_policy data source.",
				MarkdownDescription: "Name or ID of the policy whose association is broken, as listed by the `powerscale_synciq_target_policy` data source.",
				Required:            true,
				Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"force": schema.BoolAttribute{
				Description:         "Ignore any running job of the policy when breaking the association. Defaults to false.",
				MarkdownDescription: "Ignore any running job of the policy when breaking the association. Defaults to `false`.",
				Optional:            true,
			},
		},
	}
}

// Configure gets the provider client.
func (a *SyncIQTargetBreakAction) Configure(_ context.Context, req action.ConfigureRequest, resp *action.ConfigureResponse) {
	a.client = configureActionClient(req, resp)
}

// Invoke breaks the association and waits until OneFS no longer lists it.
func (a *SyncIQTargetBreakAction) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var m syncIQTargetBreakModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	policy := m.Policy.ValueString()
	api := a.client.PscaleOpenAPIClient.SyncApi
	if _, _, err := api.GetSyncv1TargetPolicy(ctx, policy).Execute(); err != nil {
		resp.Diagnostics.AddError("Error breaking the SyncIQ target association",
			fmt.Sprintf("Could not read the association %q on this cluster: %s", policy, helper.GetErrorString(err, "")))
		return
	}
	resp.SendProgress(action.InvokeProgressEvent{Message: fmt.Sprintf("Breaking the SyncIQ association %q", policy)})
	call := api.DeleteSyncv1TargetPolicy(ctx, policy)
	if m.Force.ValueBool() {
		call = call.Force(true)
	}
	if _, err := call.Execute(); err != nil && !helper.IsNotFound(err) {
		resp.Diagnostics.AddError("Error breaking the SyncIQ target association", helper.GetErrorString(err, ""))
		return
	}
	for deadline := time.Now().Add(syncIQActionTimeout); ; time.Sleep(2 * time.Second) {
		_, _, err := api.GetSyncv1TargetPolicy(ctx, policy).Execute()
		if helper.IsNotFound(err) {
			return
		}
		if time.Now().After(deadline) {
			resp.Diagnostics.AddError("Error breaking the SyncIQ target association",
				fmt.Sprintf("OneFS still lists the association %q after %s. A paused or running job can hold it: retry with force = true.", policy, syncIQActionTimeout))
			return
		}
	}
}

// NewSyncIQPolicyResetAction creates the action that resets a SyncIQ policy.
func NewSyncIQPolicyResetAction() action.Action {
	return &SyncIQPolicyResetAction{}
}

// SyncIQPolicyResetAction resets a SyncIQ policy (isi sync policies reset).
type SyncIQPolicyResetAction struct {
	client *client.Client
}

type syncIQPolicyResetModel struct {
	Policy types.String `tfsdk:"policy"`
}

// Metadata returns the action type name.
func (a *SyncIQPolicyResetAction) Metadata(_ context.Context, req action.MetadataRequest, resp *action.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_synciq_policy_reset"
}

// Schema describes the action arguments.
func (a *SyncIQPolicyResetAction) Schema(_ context.Context, _ action.SchemaRequest, resp *action.SchemaResponse) {
	const desc = "Resets a SyncIQ policy (`isi sync policies reset`): OneFS drops its incremental state and its snapshot " +
		"on the source, and the next run is a full or differential replication, which can take long. " +
		"Dell recommends a reset only for an error that cannot be fixed otherwise, and after a broken target association. " +
		"Configure the provider of this action on the **source** cluster. Requires Terraform 1.14 or later."
	resp.Schema = schema.Schema{
		Description:         desc,
		MarkdownDescription: desc,
		Attributes: map[string]schema.Attribute{
			"policy": schema.StringAttribute{
				Description:         "Name or ID of the SyncIQ policy to reset.",
				MarkdownDescription: "Name or ID of the SyncIQ policy to reset.",
				Required:            true,
				Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
			},
		},
	}
}

// Configure gets the provider client.
func (a *SyncIQPolicyResetAction) Configure(_ context.Context, req action.ConfigureRequest, resp *action.ConfigureResponse) {
	a.client = configureActionClient(req, resp)
}

// Invoke resets the policy.
func (a *SyncIQPolicyResetAction) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var m syncIQPolicyResetModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	policy := m.Policy.ValueString()
	resp.SendProgress(action.InvokeProgressEvent{Message: fmt.Sprintf("Resetting the SyncIQ policy %q", policy)})
	_, httpResp, err := a.client.PscaleOpenAPIClient.SyncPoliciesApi.CreateSyncPoliciesv1PolicyResetItem(ctx, policy).
		V1PolicyResetItem(map[string]interface{}{}).Execute()
	if err != nil && (httpResp == nil || httpResp.StatusCode != http.StatusNoContent) {
		resp.Diagnostics.AddError("Error resetting the SyncIQ policy", helper.GetErrorString(err, ""))
	}
}
