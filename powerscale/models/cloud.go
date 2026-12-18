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

package models

import "github.com/hashicorp/terraform-plugin-framework/types"

// CloudAccountResourceModel describes a CloudPools account.
type CloudAccountResourceModel struct {
	ID                     types.String `tfsdk:"id"`
	Name                   types.String `tfsdk:"name"`
	Type                   types.String `tfsdk:"type"`
	URI                    types.String `tfsdk:"uri"`
	AccountUsername        types.String `tfsdk:"account_username"`
	KeyWO                  types.String `tfsdk:"key_wo"`
	KeyWOVersion           types.Int64  `tfsdk:"key_wo_version"`
	AccountID              types.String `tfsdk:"account_id"`
	StorageRegion          types.String `tfsdk:"storage_region"`
	TelemetryBucket        types.String `tfsdk:"telemetry_bucket"`
	Proxy                  types.String `tfsdk:"proxy"`
	Enabled                types.Bool   `tfsdk:"enabled"`
	SkipSSLValidation      types.Bool   `tfsdk:"skip_ssl_validation"`
	AcknowledgeForceDelete types.Bool   `tfsdk:"acknowledge_force_delete"`
	Bucket                 types.String `tfsdk:"bucket"`
	MetadataBucket         types.String `tfsdk:"metadata_bucket"`
	Pool                   types.String `tfsdk:"pool"`
	State                  types.String `tfsdk:"state"`
	StateDetails           types.String `tfsdk:"state_details"`
	BirthClusterID         types.String `tfsdk:"birth_cluster_id"`
}

// CloudPoolResourceModel describes a CloudPools pool.
type CloudPoolResourceModel struct {
	ID                     types.String `tfsdk:"id"`
	Name                   types.String `tfsdk:"name"`
	Type                   types.String `tfsdk:"type"`
	Accounts               types.List   `tfsdk:"accounts"`
	Description            types.String `tfsdk:"description"`
	Vendor                 types.String `tfsdk:"vendor"`
	AcknowledgeForceDelete types.Bool   `tfsdk:"acknowledge_force_delete"`
	State                  types.String `tfsdk:"state"`
	StateDetails           types.String `tfsdk:"state_details"`
	BirthClusterID         types.String `tfsdk:"birth_cluster_id"`
}

// CloudSettingsResourceModel describes the cluster-wide CloudPools settings: the defaults new file pool policies
// take for their cloud parameters (`isi cloud settings modify --default-*`).
type CloudSettingsResourceModel struct {
	ID                                types.String `tfsdk:"id"`
	DefaultArchiveSnapshotFiles       types.Bool   `tfsdk:"default_archive_snapshot_files"`
	DefaultCacheExpiration            types.Int64  `tfsdk:"default_cache_expiration"`
	DefaultCacheReadAhead             types.String `tfsdk:"default_cache_read_ahead"`
	DefaultCacheType                  types.String `tfsdk:"default_cache_type"`
	DefaultCompressionEnabled         types.Bool   `tfsdk:"default_compression_enabled"`
	DefaultDataRetention              types.Int64  `tfsdk:"default_data_retention"`
	DefaultEncryptionEnabled          types.Bool   `tfsdk:"default_encryption_enabled"`
	DefaultFullBackupRetention        types.Int64  `tfsdk:"default_full_backup_retention"`
	DefaultIncrementalBackupRetention types.Int64  `tfsdk:"default_incremental_backup_retention"`
	DefaultWritebackFrequency         types.Int64  `tfsdk:"default_writeback_frequency"`
}

// CloudAccountDataSourceModel lists CloudPools accounts.
type CloudAccountDataSourceModel struct {
	ID       types.String                    `tfsdk:"id"`
	Accounts []CloudAccountDataSourceItem    `tfsdk:"accounts"`
	Filter   *CloudDataSourceNameFilterModel `tfsdk:"filter"`
}

// CloudAccountDataSourceItem is one CloudPools account of the data source (never its key).
type CloudAccountDataSourceItem struct {
	ID                types.String `tfsdk:"id"`
	Name              types.String `tfsdk:"name"`
	Type              types.String `tfsdk:"type"`
	URI               types.String `tfsdk:"uri"`
	AccountUsername   types.String `tfsdk:"account_username"`
	AccountID         types.String `tfsdk:"account_id"`
	StorageRegion     types.String `tfsdk:"storage_region"`
	TelemetryBucket   types.String `tfsdk:"telemetry_bucket"`
	Proxy             types.String `tfsdk:"proxy"`
	Enabled           types.Bool   `tfsdk:"enabled"`
	SkipSSLValidation types.Bool   `tfsdk:"skip_ssl_validation"`
	Bucket            types.String `tfsdk:"bucket"`
	MetadataBucket    types.String `tfsdk:"metadata_bucket"`
	Pool              types.String `tfsdk:"pool"`
	State             types.String `tfsdk:"state"`
	StateDetails      types.String `tfsdk:"state_details"`
	BirthClusterID    types.String `tfsdk:"birth_cluster_id"`
}

// CloudPoolDataSourceModel lists CloudPools pools.
type CloudPoolDataSourceModel struct {
	ID     types.String                    `tfsdk:"id"`
	Pools  []CloudPoolDataSourceItem       `tfsdk:"pools"`
	Filter *CloudDataSourceNameFilterModel `tfsdk:"filter"`
}

// CloudPoolDataSourceItem is one CloudPools pool of the data source.
type CloudPoolDataSourceItem struct {
	ID             types.String `tfsdk:"id"`
	Name           types.String `tfsdk:"name"`
	Type           types.String `tfsdk:"type"`
	Accounts       types.List   `tfsdk:"accounts"`
	Description    types.String `tfsdk:"description"`
	Vendor         types.String `tfsdk:"vendor"`
	State          types.String `tfsdk:"state"`
	StateDetails   types.String `tfsdk:"state_details"`
	BirthClusterID types.String `tfsdk:"birth_cluster_id"`
}

// CloudDataSourceNameFilterModel filters CloudPools accounts or pools by name.
type CloudDataSourceNameFilterModel struct {
	Names []types.String `tfsdk:"names"`
}
