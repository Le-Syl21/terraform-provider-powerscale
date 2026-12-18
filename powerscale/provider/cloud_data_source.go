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

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &CloudAccountDataSource{}
	_ datasource.DataSourceWithConfigure = &CloudAccountDataSource{}
	_ datasource.DataSource              = &CloudPoolDataSource{}
	_ datasource.DataSourceWithConfigure = &CloudPoolDataSource{}
	_ datasource.DataSource              = &CloudSettingsDataSource{}
	_ datasource.DataSourceWithConfigure = &CloudSettingsDataSource{}
)

func configureCloudDataSource(req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) *client.Client {
	if req.ProviderData == nil {
		return nil
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", fmt.Sprintf("Expected *client.Client, got: %T.", req.ProviderData))
		return nil
	}
	return c
}

func computedStrings(names ...string) map[string]schema.Attribute {
	out := map[string]schema.Attribute{}
	for _, n := range names {
		out[n] = schema.StringAttribute{Description: n, MarkdownDescription: n, Computed: true}
	}
	return out
}

func nameFilterBlock(what string) map[string]schema.Block {
	return map[string]schema.Block{
		"filter": schema.SingleNestedBlock{
			Attributes: map[string]schema.Attribute{
				"names": schema.SetAttribute{
					Description:         "Names of the " + what + " to return (all when not set).",
					MarkdownDescription: "Names of the " + what + " to return (all when not set).",
					Optional:            true, ElementType: types.StringType,
				},
			},
		},
	}
}

func wanted(filter *models.CloudDataSourceNameFilterModel) map[string]bool {
	if filter == nil || len(filter.Names) == 0 {
		return nil
	}
	out := map[string]bool{}
	for _, n := range filter.Names {
		out[n.ValueString()] = true
	}
	return out
}

func missing(want map[string]bool, found map[string]bool) []string {
	var out []string
	for n := range want {
		if !found[n] {
			out = append(out, n)
		}
	}
	return out
}

// NewCloudAccountDataSource creates the data source.
func NewCloudAccountDataSource() datasource.DataSource {
	return &CloudAccountDataSource{}
}

// CloudAccountDataSource lists CloudPools accounts.
type CloudAccountDataSource struct {
	client *client.Client
}

// Metadata describes the data source.
func (d *CloudAccountDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cloud_account"
}

// Schema describes the data source.
func (d *CloudAccountDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	item := computedStrings("id", "name", "type", "uri", "account_username", "account_id", "storage_region",
		"telemetry_bucket", "proxy", "bucket", "metadata_bucket", "pool", "state", "state_details", "birth_cluster_id")
	item["enabled"] = schema.BoolAttribute{Description: "enabled", MarkdownDescription: "enabled", Computed: true}
	item["skip_ssl_validation"] = schema.BoolAttribute{Description: "skip_ssl_validation", MarkdownDescription: "skip_ssl_validation", Computed: true}
	resp.Schema = schema.Schema{
		Description:         "Lists CloudPools accounts (isi cloud accounts), without their keys.",
		MarkdownDescription: "Lists CloudPools accounts (`isi cloud accounts`), without their keys.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Description: "Placeholder.", MarkdownDescription: "Placeholder.", Computed: true},
			"accounts": schema.ListNestedAttribute{
				Description: "CloudPools accounts.", MarkdownDescription: "CloudPools accounts.", Computed: true,
				NestedObject: schema.NestedAttributeObject{Attributes: item},
			},
		},
		Blocks: nameFilterBlock("accounts"),
	}
}

// Configure gets the client.
func (d *CloudAccountDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureCloudDataSource(req, resp)
}

// Read lists the accounts.
func (d *CloudAccountDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state models.CloudAccountDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	accounts, err := helper.ListCloudAccounts(ctx, d.client)
	if err != nil {
		resp.Diagnostics.AddError("Error listing the cloud accounts", err.Error())
		return
	}
	want, found := wanted(state.Filter), map[string]bool{}
	state.Accounts = []models.CloudAccountDataSourceItem{}
	for i := range accounts {
		name := accounts[i].GetName()
		if want != nil && !want[name] {
			continue
		}
		found[name] = true
		state.Accounts = append(state.Accounts, helper.CloudAccountItem(&accounts[i]))
	}
	if miss := missing(want, found); len(miss) > 0 {
		resp.Diagnostics.AddError("Cloud accounts not found", fmt.Sprintf("No cloud account named %v.", miss))
		return
	}
	state.ID = types.StringValue("cloud_account_datasource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// NewCloudPoolDataSource creates the data source.
func NewCloudPoolDataSource() datasource.DataSource {
	return &CloudPoolDataSource{}
}

// CloudPoolDataSource lists CloudPools pools.
type CloudPoolDataSource struct {
	client *client.Client
}

// Metadata describes the data source.
func (d *CloudPoolDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cloud_pool"
}

// Schema describes the data source.
func (d *CloudPoolDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	item := computedStrings("id", "name", "type", "description", "vendor", "state", "state_details", "birth_cluster_id")
	item["accounts"] = schema.ListAttribute{Description: "accounts", MarkdownDescription: "accounts", Computed: true, ElementType: types.StringType}
	resp.Schema = schema.Schema{
		Description:         "Lists CloudPools pools (isi cloud pools).",
		MarkdownDescription: "Lists CloudPools pools (`isi cloud pools`).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Description: "Placeholder.", MarkdownDescription: "Placeholder.", Computed: true},
			"pools": schema.ListNestedAttribute{
				Description: "CloudPools pools.", MarkdownDescription: "CloudPools pools.", Computed: true,
				NestedObject: schema.NestedAttributeObject{Attributes: item},
			},
		},
		Blocks: nameFilterBlock("pools"),
	}
}

// Configure gets the client.
func (d *CloudPoolDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureCloudDataSource(req, resp)
}

// Read lists the pools.
func (d *CloudPoolDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state models.CloudPoolDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	pools, err := helper.ListCloudPools(ctx, d.client)
	if err != nil {
		resp.Diagnostics.AddError("Error listing the cloud pools", err.Error())
		return
	}
	want, found := wanted(state.Filter), map[string]bool{}
	state.Pools = []models.CloudPoolDataSourceItem{}
	for i := range pools {
		name := pools[i].GetName()
		if want != nil && !want[name] {
			continue
		}
		found[name] = true
		state.Pools = append(state.Pools, helper.CloudPoolItem(&pools[i]))
	}
	if miss := missing(want, found); len(miss) > 0 {
		resp.Diagnostics.AddError("Cloud pools not found", fmt.Sprintf("No cloud pool named %v.", miss))
		return
	}
	state.ID = types.StringValue("cloud_pool_datasource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// NewCloudSettingsDataSource creates the data source.
func NewCloudSettingsDataSource() datasource.DataSource {
	return &CloudSettingsDataSource{}
}

// CloudSettingsDataSource reads the cluster-wide CloudPools settings.
type CloudSettingsDataSource struct {
	client *client.Client
}

// Metadata describes the data source.
func (d *CloudSettingsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cloud_settings"
}

// Schema describes the data source.
func (d *CloudSettingsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs := map[string]schema.Attribute{}
	for name, a := range cloudSettingsAttributes() {
		desc := a.GetDescription()
		switch name {
		case "default_archive_snapshot_files", "default_compression_enabled", "default_encryption_enabled":
			attrs[name] = schema.BoolAttribute{Description: desc, MarkdownDescription: a.GetMarkdownDescription(), Computed: true}
		case "id", "default_cache_read_ahead", "default_cache_type":
			attrs[name] = schema.StringAttribute{Description: desc, MarkdownDescription: a.GetMarkdownDescription(), Computed: true}
		default:
			attrs[name] = schema.Int64Attribute{Description: desc, MarkdownDescription: a.GetMarkdownDescription(), Computed: true}
		}
	}
	resp.Schema = schema.Schema{
		Description:         "Reads the cluster-wide CloudPools settings (isi cloud settings).",
		MarkdownDescription: "Reads the cluster-wide CloudPools settings (`isi cloud settings`).",
		Attributes:          attrs,
	}
}

// Configure gets the client.
func (d *CloudSettingsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureCloudDataSource(req, resp)
}

// Read reads the settings.
func (d *CloudSettingsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	settings, err := helper.GetCloudSettings(ctx, d.client)
	if err != nil {
		resp.Diagnostics.AddError("Error reading the cloud settings", err.Error())
		return
	}
	var state models.CloudSettingsResourceModel
	helper.CloudSettingsState(settings, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
