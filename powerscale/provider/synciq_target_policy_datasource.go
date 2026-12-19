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

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &SyncIQTargetPolicyDataSource{}
	_ datasource.DataSourceWithConfigure = &SyncIQTargetPolicyDataSource{}
)

// SyncIQTargetPolicyDataSource lists the SyncIQ policies of other clusters that replicate to this one.
type SyncIQTargetPolicyDataSource struct {
	client *client.Client
}

// NewSyncIQTargetPolicyDataSource lists the SyncIQ target policies.
func NewSyncIQTargetPolicyDataSource() datasource.DataSource {
	return &SyncIQTargetPolicyDataSource{}
}

type syncIQTargetPolicyItem struct {
	ID                      types.String `tfsdk:"id"`
	Name                    types.String `tfsdk:"name"`
	TargetPath              types.String `tfsdk:"target_path"`
	SourceHost              types.String `tfsdk:"source_host"`
	SourceClusterGUID       types.String `tfsdk:"source_cluster_guid"`
	FailoverFailbackState   types.String `tfsdk:"failover_failback_state"`
	LastJobState            types.String `tfsdk:"last_job_state"`
	LastSourceCoordinatorIP types.String `tfsdk:"last_source_coordinator_ip"`
	LastUpdateFromSource    types.Int64  `tfsdk:"last_update_from_source"`
	LegacyPolicy            types.Bool   `tfsdk:"legacy_policy"`
}

type syncIQTargetPolicyFilter struct {
	Name types.String `tfsdk:"name"`
}

type syncIQTargetPolicyDataSourceModel struct {
	ID       types.String              `tfsdk:"id"`
	Policies []syncIQTargetPolicyItem  `tfsdk:"policies"`
	Filter   *syncIQTargetPolicyFilter `tfsdk:"filter"`
}

// Metadata describes the data source arguments.
func (d *SyncIQTargetPolicyDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_synciq_target_policy"
}

// Schema describes the data source arguments.
func (d *SyncIQTargetPolicyDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	str := func(desc string) schema.StringAttribute {
		return schema.StringAttribute{Description: desc, MarkdownDescription: desc, Computed: true}
	}
	desc := "Lists the SyncIQ policies of other clusters that replicate to this cluster (isi sync target list), with " +
		"their failover / failback state: writes_disabled while the source replicates, writes_enabled after a failover " +
		"(allow_write)."
	resp.Schema = schema.Schema{
		Description: desc, MarkdownDescription: desc,
		Attributes: map[string]schema.Attribute{
			"id": str("Placeholder identifier."),
			"policies": schema.ListNestedAttribute{
				Description: "The target policies.", MarkdownDescription: "The target policies.", Computed: true,
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"id":                         str("Identifier of the policy on its source cluster."),
					"name":                       str("Name of the policy."),
					"target_path":                str("Directory of this cluster the policy replicates to."),
					"source_host":                str("Name of the source cluster."),
					"source_cluster_guid":        str("GUID of the source cluster."),
					"failover_failback_state":    str("Failover / failback state of the target directory."),
					"last_job_state":             str("State of the last job of the policy."),
					"last_source_coordinator_ip": str("Address of the source node that coordinated the last job."),
					"last_update_from_source": schema.Int64Attribute{
						Description:         "Time of the last update from the source, as a UNIX epoch.",
						MarkdownDescription: "Time of the last update from the source, as a UNIX epoch.", Computed: true,
					},
					"legacy_policy": schema.BoolAttribute{
						Description: "Whether the policy comes from an old OneFS release.", MarkdownDescription: "Whether the policy comes from an old OneFS release.",
						Computed: true,
					},
				}},
			},
		},
		Blocks: map[string]schema.Block{
			"filter": schema.SingleNestedBlock{
				Attributes: map[string]schema.Attribute{
					"name": schema.StringAttribute{
						Description: "Only the policy with this name.", MarkdownDescription: "Only the policy with this name.",
						Optional: true,
					},
				},
			},
		},
	}
}

// Configure gets the client.
func (d *SyncIQTargetPolicyDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", fmt.Sprintf("Expected *client.Client, got: %T.", req.ProviderData))
		return
	}
	d.client = c
}

// Read lists the target policies.
func (d *SyncIQTargetPolicyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var m syncIQTargetPolicyDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	m.ID = types.StringValue("synciq_target_policy")
	m.Policies = []syncIQTargetPolicyItem{}
	call := d.client.PscaleOpenAPIClient.SyncApi.GetSyncv1TargetPolicies(ctx)
	for {
		page, _, err := call.Execute()
		if err != nil {
			resp.Diagnostics.AddError("Error listing the SyncIQ target policies", helper.GetErrorString(err, ""))
			return
		}
		for _, p := range page.Policies {
			if m.Filter != nil && !m.Filter.Name.IsNull() && p.Name != m.Filter.Name.ValueString() {
				continue
			}
			m.Policies = append(m.Policies, syncIQTargetPolicyItem{
				ID: types.StringValue(p.Id), Name: types.StringValue(p.Name), TargetPath: types.StringValue(p.TargetPath),
				SourceHost: types.StringValue(p.SourceHost), SourceClusterGUID: types.StringValue(p.SourceClusterGuid),
				FailoverFailbackState: types.StringValue(p.FailoverFailbackState), LastJobState: types.StringValue(p.LastJobState),
				LastSourceCoordinatorIP: types.StringValue(p.LastSourceCoordinatorIp),
				LastUpdateFromSource:    types.Int64Value(int64(p.LastUpdateFromSource)), LegacyPolicy: types.BoolValue(p.LegacyPolicy),
			})
		}
		if page.Resume == nil || *page.Resume == "" {
			break
		}
		call = d.client.PscaleOpenAPIClient.SyncApi.GetSyncv1TargetPolicies(ctx).Resume(*page.Resume)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
