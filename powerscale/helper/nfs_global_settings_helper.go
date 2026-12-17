/*
Copyright (c) 2024 Dell Inc., or its subsidiaries. All Rights Reserved.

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
	"fmt"
	"terraform-provider-powerscale/powerscale/models"

	powerscale "dell/powerscale-go-client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"terraform-provider-powerscale/client"
	"time"
)

// GetNfsGlobalSettings retrieve nfs global settings.
func GetNfsGlobalSettings(ctx context.Context, client *client.Client) (*powerscale.V12NfsSettingsGlobal, error) {
	nfsGlobalSettings, _, err := client.PscaleOpenAPIClient.ProtocolsApi.GetProtocolsv12NfsSettingsGlobal(ctx).Execute()
	return nfsGlobalSettings, err
}

// UpdateNfsGlobalSettings update nfs global settings.
func UpdateNfsGlobalSettings(ctx context.Context, client *client.Client, v12NfsSettingsGlobal powerscale.V12NfsSettingsGlobalSettings) error {
	wasRunning := true
	if v12NfsSettingsGlobal.Service != nil && *v12NfsSettingsGlobal.Service {
		if current, err := GetNfsGlobalSettings(ctx, client); err == nil && current.Settings != nil {
			wasRunning = current.Settings.GetService()
		}
	}
	_, err := client.PscaleOpenAPIClient.ProtocolsApi.UpdateProtocolsv12NfsSettingsGlobal(ctx).V12NfsSettingsGlobal(v12NfsSettingsGlobal).Execute()
	if err == nil && !wasRunning {
		waitForNfsService(ctx, client)
	}
	return err
}

// NfsGlobalSettingsNotApplied lists the configured settings the cluster does not hold after an update. OneFS
// accepts some values and ignores them with only a warning in the answer, such as nfsv3_rdma_enabled on a
// cluster without RDMA-capable network interfaces ("Cluster does not have any RDMA capable NICs").
func NfsGlobalSettingsNotApplied(plan, actual models.NfsGlobalSettingsModel) []string {
	var left []string
	for _, c := range []struct {
		name         string
		want, actual attr.Value
	}{
		{"nfsv3_enabled", plan.Nfsv3Enabled, actual.Nfsv3Enabled},
		{"nfsv3_rdma_enabled", plan.Nfsv3RdmaEnabled, actual.Nfsv3RdmaEnabled},
		{"nfsv4_enabled", plan.Nfsv4Enabled, actual.Nfsv4Enabled},
		{"rpc_maxthreads", plan.RPCMaxthreads, actual.RPCMaxthreads},
		{"rpc_minthreads", plan.RPCMinthreads, actual.RPCMinthreads},
		{"rquota_enabled", plan.RquotaEnabled, actual.RquotaEnabled},
		{"service", plan.Service, actual.Service},
	} {
		if !c.want.IsNull() && !c.want.IsUnknown() && !c.want.Equal(c.actual) {
			left = append(left, fmt.Sprintf("%s (asked %s, the cluster has %s)", c.name, c.want, c.actual))
		}
	}
	return left
}

// nfsServiceStartTimeout bounds the wait for the NFS service to answer once it is turned on.
var nfsServiceStartTimeout = 60 * time.Second

// waitForNfsService waits until the NFS service answers after being turned on. For a few seconds OneFS fails
// NFS changes with 500 (STATUS_UNSUCCESSFUL): an alias or export settings applied in the same run, right after
// this resource, would fail (and an alias would be created all the same). An empty update of the export
// settings changes nothing and fails the same way, so it tells when the service is ready.
func waitForNfsService(ctx context.Context, client *client.Client) {
	deadline := time.Now().Add(nfsServiceStartTimeout)
	for {
		_, err := client.PscaleOpenAPIClient.ProtocolsApi.UpdateProtocolsv2NfsSettingsExport(ctx).
			V2NfsSettingsExport(powerscale.V2NfsSettingsExportSettings{}).Execute()
		if err == nil || time.Now().After(deadline) {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}
