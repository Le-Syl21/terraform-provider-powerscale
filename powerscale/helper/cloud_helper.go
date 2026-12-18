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

package helper

import (
	"context"
	powerscale "dell/powerscale-go-client"
	"fmt"
	"terraform-provider-powerscale/client"
	"terraform-provider-powerscale/powerscale/models"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// cloudError flattens an API error the way the other helpers do.
func cloudError(what string, err error) error {
	return fmt.Errorf("%s", GetErrorString(err, fmt.Sprintf("Could not %s with error: ", what)))
}

// GetCloudAccount returns the CloudPools account named name. The error matches IsNotFound when there is none.
func GetCloudAccount(ctx context.Context, client *client.Client, name string) (*powerscale.V7CloudAccountExtended, error) {
	resp, _, err := client.PscaleOpenAPIClient.CloudApi.GetCloudv7CloudAccount(ctx, name).Execute()
	if err != nil {
		return nil, cloudError("read cloud account "+name, err)
	}
	if resp == nil || len(resp.Accounts) == 0 {
		return nil, fmt.Errorf("could not read cloud account %s: %s", name, notFoundStatus)
	}
	return &resp.Accounts[0], nil
}

// ListCloudAccounts returns every CloudPools account.
func ListCloudAccounts(ctx context.Context, client *client.Client) ([]powerscale.V7CloudAccountExtended, error) {
	var out []powerscale.V7CloudAccountExtended
	req := client.PscaleOpenAPIClient.CloudApi.ListCloudv7CloudAccounts(ctx)
	for {
		resp, _, err := req.Execute()
		if err != nil {
			return nil, cloudError("list cloud accounts", err)
		}
		out = append(out, resp.Accounts...)
		if resp.Resume == nil || *resp.Resume == "" {
			return out, nil
		}
		req = client.PscaleOpenAPIClient.CloudApi.ListCloudv7CloudAccounts(ctx).Resume(*resp.Resume)
	}
}

// CloudAccountState copies what OneFS reports of an account into the resource model. The key never comes back.
func CloudAccountState(account *powerscale.V7CloudAccountExtended, state *models.CloudAccountResourceModel) {
	state.ID = types.StringPointerValue(account.Id)
	state.Name = types.StringPointerValue(account.Name)
	state.Type = types.StringPointerValue(account.Type)
	state.URI = types.StringPointerValue(account.Uri)
	state.AccountUsername = types.StringPointerValue(account.AccountUsername)
	state.AccountID = types.StringValue(string(account.GetAccountId()))
	state.StorageRegion = types.StringValue(account.GetStorageRegion())
	state.TelemetryBucket = types.StringValue(account.GetTelemetryBucket())
	state.Proxy = types.StringValue(account.GetProxy())
	state.Enabled = types.BoolPointerValue(account.Enabled)
	state.SkipSSLValidation = types.BoolPointerValue(account.SkipSslValidation)
	state.Bucket = types.StringValue(account.GetBucket())
	state.MetadataBucket = types.StringValue(account.GetMetadataBucket())
	state.Pool = types.StringValue(account.GetPool())
	state.State = types.StringValue(account.GetState())
	state.StateDetails = types.StringValue(account.GetStateDetails())
	state.BirthClusterID = types.StringValue(account.GetBirthClusterId())
}

// CloudAccountItem maps an account for the data source.
func CloudAccountItem(account *powerscale.V7CloudAccountExtended) models.CloudAccountDataSourceItem {
	var m models.CloudAccountResourceModel
	CloudAccountState(account, &m)
	return models.CloudAccountDataSourceItem{
		ID: m.ID, Name: m.Name, Type: m.Type, URI: m.URI, AccountUsername: m.AccountUsername, AccountID: m.AccountID,
		StorageRegion: m.StorageRegion, TelemetryBucket: m.TelemetryBucket, Proxy: m.Proxy, Enabled: m.Enabled,
		SkipSSLValidation: m.SkipSSLValidation, Bucket: m.Bucket, MetadataBucket: m.MetadataBucket, Pool: m.Pool,
		State: m.State, StateDetails: m.StateDetails, BirthClusterID: m.BirthClusterID,
	}
}

// CreateCloudAccount creates the account of the plan with the given key.
func CreateCloudAccount(ctx context.Context, client *client.Client, plan *models.CloudAccountResourceModel, key *string) error {
	body := powerscale.V7CloudAccount{
		Name:              plan.Name.ValueString(),
		Type:              plan.Type.ValueString(),
		Uri:               plan.URI.ValueString(),
		AccountUsername:   KnownStringPointer(plan.AccountUsername),
		Key:               key,
		StorageRegion:     KnownStringPointer(plan.StorageRegion),
		TelemetryBucket:   KnownStringPointer(plan.TelemetryBucket),
		Proxy:             KnownStringPointer(plan.Proxy),
		Enabled:           KnownBoolPointer(plan.Enabled),
		SkipSslValidation: KnownBoolPointer(plan.SkipSSLValidation),
	}
	if id := KnownStringPointer(plan.AccountID); id != nil {
		v := powerscale.StringOrInteger(*id)
		body.AccountId = &v
	}
	if _, _, err := client.PscaleOpenAPIClient.CloudApi.CreateCloudv7CloudAccount(ctx).V7CloudAccount(body).Execute(); err != nil {
		return cloudError("create cloud account "+plan.Name.ValueString(), err)
	}
	return nil
}

// UpdateCloudAccount sends what changed between state and plan; key is nil unless a new key is to be sent.
func UpdateCloudAccount(ctx context.Context, client *client.Client, state, plan *models.CloudAccountResourceModel, key *string) error {
	body := powerscale.V7CloudAccountExtendedExtended{Key: key}
	changed := key != nil
	setString := func(s, p types.String, dst **string) {
		if Changed(s, p) {
			*dst, changed = p.ValueStringPointer(), true
		}
	}
	setBool := func(s, p types.Bool, dst **bool) {
		if Changed(s, p) {
			*dst, changed = p.ValueBoolPointer(), true
		}
	}
	setString(state.Name, plan.Name, &body.Name)
	setString(state.URI, plan.URI, &body.Uri)
	setString(state.AccountUsername, plan.AccountUsername, &body.AccountUsername)
	setString(state.StorageRegion, plan.StorageRegion, &body.StorageRegion)
	setString(state.TelemetryBucket, plan.TelemetryBucket, &body.TelemetryBucket)
	setString(state.Proxy, plan.Proxy, &body.Proxy)
	setBool(state.Enabled, plan.Enabled, &body.Enabled)
	setBool(state.SkipSSLValidation, plan.SkipSSLValidation, &body.SkipSslValidation)
	if Changed(state.AccountID, plan.AccountID) {
		v := powerscale.StringOrInteger(plan.AccountID.ValueString())
		body.AccountId, changed = &v, true
	}
	if !changed {
		return nil
	}
	if _, err := client.PscaleOpenAPIClient.CloudApi.UpdateCloudv7CloudAccount(ctx, state.ID.ValueString()).V7CloudAccount(body).Execute(); err != nil {
		return cloudError("update cloud account "+state.Name.ValueString(), err)
	}
	return nil
}

// DeleteCloudAccount deletes an account. OneFS only deletes one when told that the data it holds may be lost.
func DeleteCloudAccount(ctx context.Context, client *client.Client, id string) error {
	_, err := client.PscaleOpenAPIClient.CloudApi.DeleteCloudv7CloudAccount(ctx, id).AcknowledgeForceDelete("1").Execute()
	if err != nil && !IsNotFound(err) {
		return cloudError("delete cloud account "+id, err)
	}
	return nil
}

// GetCloudPool returns the CloudPools pool named name. The error matches IsNotFound when there is none.
func GetCloudPool(ctx context.Context, client *client.Client, name string) (*powerscale.V7CloudPoolExtended, error) {
	resp, _, err := client.PscaleOpenAPIClient.CloudApi.GetCloudv7CloudPool(ctx, name).Execute()
	if err != nil {
		return nil, cloudError("read cloud pool "+name, err)
	}
	if resp == nil || len(resp.Pools) == 0 {
		return nil, fmt.Errorf("could not read cloud pool %s: %s", name, notFoundStatus)
	}
	return &resp.Pools[0], nil
}

// ListCloudPools returns every CloudPools pool.
func ListCloudPools(ctx context.Context, client *client.Client) ([]powerscale.V7CloudPoolExtended, error) {
	var out []powerscale.V7CloudPoolExtended
	req := client.PscaleOpenAPIClient.CloudApi.ListCloudv7CloudPools(ctx)
	for {
		resp, _, err := req.Execute()
		if err != nil {
			return nil, cloudError("list cloud pools", err)
		}
		out = append(out, resp.Pools...)
		if resp.Resume == nil || *resp.Resume == "" {
			return out, nil
		}
		req = client.PscaleOpenAPIClient.CloudApi.ListCloudv7CloudPools(ctx).Resume(*resp.Resume)
	}
}

// CloudPoolState copies what OneFS reports of a pool into the resource model.
func CloudPoolState(pool *powerscale.V7CloudPoolExtended, state *models.CloudPoolResourceModel) {
	state.ID = types.StringPointerValue(pool.Id)
	state.Name = types.StringPointerValue(pool.Name)
	state.Type = types.StringPointerValue(pool.Type)
	accounts := make([]types.String, 0, len(pool.Accounts))
	for _, a := range pool.Accounts {
		accounts = append(accounts, types.StringValue(a))
	}
	state.Accounts, _ = types.ListValueFrom(context.Background(), types.StringType, accounts)
	state.Description = types.StringValue(pool.GetDescription())
	state.Vendor = types.StringValue(pool.GetVendor())
	state.State = types.StringValue(pool.GetState())
	state.StateDetails = types.StringValue(pool.GetStateDetails())
	state.BirthClusterID = types.StringValue(pool.GetBirthClusterId())
}

// CloudPoolItem maps a pool for the data source.
func CloudPoolItem(pool *powerscale.V7CloudPoolExtended) models.CloudPoolDataSourceItem {
	var m models.CloudPoolResourceModel
	CloudPoolState(pool, &m)
	return models.CloudPoolDataSourceItem{
		ID: m.ID, Name: m.Name, Type: m.Type, Accounts: m.Accounts, Description: m.Description, Vendor: m.Vendor,
		State: m.State, StateDetails: m.StateDetails, BirthClusterID: m.BirthClusterID,
	}
}

func poolAccounts(ctx context.Context, plan *models.CloudPoolResourceModel) ([]string, error) {
	var accounts []string
	if diags := plan.Accounts.ElementsAs(ctx, &accounts, false); diags.HasError() {
		return nil, fmt.Errorf("invalid accounts: %v", diags)
	}
	return accounts, nil
}

// CreateCloudPool creates the pool of the plan.
func CreateCloudPool(ctx context.Context, client *client.Client, plan *models.CloudPoolResourceModel) error {
	accounts, err := poolAccounts(ctx, plan)
	if err != nil {
		return err
	}
	body := powerscale.V7CloudPool{
		Name:        plan.Name.ValueString(),
		Type:        plan.Type.ValueString(),
		Accounts:    accounts,
		Description: KnownStringPointer(plan.Description),
		Vendor:      KnownStringPointer(plan.Vendor),
	}
	if _, _, err := client.PscaleOpenAPIClient.CloudApi.CreateCloudv7CloudPool(ctx).V7CloudPool(body).Execute(); err != nil {
		return cloudError("create cloud pool "+plan.Name.ValueString(), err)
	}
	return nil
}

// UpdateCloudPool sends what changed between state and plan.
func UpdateCloudPool(ctx context.Context, client *client.Client, state, plan *models.CloudPoolResourceModel) error {
	body := powerscale.V7CloudPoolExtendedExtended{}
	changed := false
	if Changed(state.Name, plan.Name) {
		body.Name, changed = plan.Name.ValueStringPointer(), true
	}
	if Changed(state.Description, plan.Description) {
		body.Description, changed = plan.Description.ValueStringPointer(), true
	}
	if Changed(state.Vendor, plan.Vendor) {
		body.Vendor, changed = plan.Vendor.ValueStringPointer(), true
	}
	if Changed(state.Accounts, plan.Accounts) {
		accounts, err := poolAccounts(ctx, plan)
		if err != nil {
			return err
		}
		body.Accounts, changed = accounts, true
	}
	if !changed {
		return nil
	}
	if _, err := client.PscaleOpenAPIClient.CloudApi.UpdateCloudv7CloudPool(ctx, state.ID.ValueString()).V7CloudPool(body).Execute(); err != nil {
		return cloudError("update cloud pool "+state.Name.ValueString(), err)
	}
	return nil
}

// DeleteCloudPool deletes a pool. OneFS only deletes one when told that the data it holds may be lost.
func DeleteCloudPool(ctx context.Context, client *client.Client, id string) error {
	_, err := client.PscaleOpenAPIClient.CloudApi.DeleteCloudv7CloudPool(ctx, id).AcknowledgeForceDelete("1").Execute()
	if err != nil && !IsNotFound(err) {
		return cloudError("delete cloud pool "+id, err)
	}
	return nil
}

// GetCloudSettings returns the cluster-wide CloudPools settings.
func GetCloudSettings(ctx context.Context, client *client.Client) (*powerscale.V3CloudSettingsSettings, error) {
	resp, _, err := client.PscaleOpenAPIClient.CloudApi.GetCloudv3CloudSettings(ctx).Execute()
	if err != nil {
		return nil, cloudError("read cloud settings", err)
	}
	if resp.Settings == nil {
		return nil, fmt.Errorf("could not read cloud settings: empty answer")
	}
	return resp.Settings, nil
}

// CloudSettingsState copies the file pool policy defaults OneFS reports into the model.
func CloudSettingsState(settings *powerscale.V3CloudSettingsSettings, state *models.CloudSettingsResourceModel) {
	state.ID = types.StringValue("cloud_settings")
	d := settings.CloudPolicyDefaults
	if d == nil {
		return
	}
	state.DefaultArchiveSnapshotFiles = types.BoolPointerValue(d.ArchiveSnapshotFiles)
	state.DefaultCompressionEnabled = types.BoolPointerValue(d.Compression)
	state.DefaultEncryptionEnabled = types.BoolPointerValue(d.Encryption)
	state.DefaultDataRetention = int32Value(d.DataRetention)
	state.DefaultFullBackupRetention = int32Value(d.FullBackupRetention)
	state.DefaultIncrementalBackupRetention = int32Value(d.IncrementalBackupRetention)
	state.DefaultWritebackFrequency = int32Value(d.WritebackFrequency)
	if d.Cache != nil {
		state.DefaultCacheExpiration = int32Value(d.Cache.Expiration)
		state.DefaultCacheReadAhead = types.StringPointerValue(d.Cache.ReadAhead)
		state.DefaultCacheType = types.StringPointerValue(d.Cache.Type)
	}
}

// UpdateCloudSettings sends the configured defaults (only the known values).
func UpdateCloudSettings(ctx context.Context, client *client.Client, plan *models.CloudSettingsResourceModel) error {
	defaults := powerscale.V3CloudSettingsSettingsCloudPolicyDefaults{
		ArchiveSnapshotFiles:       KnownBoolPointer(plan.DefaultArchiveSnapshotFiles),
		Compression:                KnownBoolPointer(plan.DefaultCompressionEnabled),
		Encryption:                 KnownBoolPointer(plan.DefaultEncryptionEnabled),
		DataRetention:              knownInt32(plan.DefaultDataRetention),
		FullBackupRetention:        knownInt32(plan.DefaultFullBackupRetention),
		IncrementalBackupRetention: knownInt32(plan.DefaultIncrementalBackupRetention),
		WritebackFrequency:         knownInt32(plan.DefaultWritebackFrequency),
	}
	cache := powerscale.V3CloudSettingsSettingsCloudPolicyDefaultsCache{
		Expiration: knownInt32(plan.DefaultCacheExpiration),
		ReadAhead:  KnownStringPointer(plan.DefaultCacheReadAhead),
		Type:       KnownStringPointer(plan.DefaultCacheType),
	}
	if cache.Expiration != nil || cache.ReadAhead != nil || cache.Type != nil {
		defaults.Cache = &cache
	}
	body := powerscale.V3CloudSettingsSettings{CloudPolicyDefaults: &defaults}
	if _, err := client.PscaleOpenAPIClient.CloudApi.UpdateCloudv3CloudSettings(ctx).V3CloudSettings(body).Execute(); err != nil {
		return cloudError("update cloud settings", err)
	}
	return nil
}

// int32Value converts a duration OneFS reports as int32 seconds.
func int32Value(v *int32) types.Int64 {
	if v == nil {
		return types.Int64Null()
	}
	return types.Int64Value(int64(*v))
}

// knownInt32 returns the planned value for an int32 field, nil when null or unknown (the schema bounds it to int32).
func knownInt32(v types.Int64) *int32 {
	p := KnownInt64Pointer(v)
	if p == nil {
		return nil
	}
	i := int32(*p) // #nosec G115 -- bounded by the schema validators
	return &i
}
