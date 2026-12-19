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
	"github.com/hashicorp/terraform-plugin-framework/types"
	"terraform-provider-powerscale/client"
	"time"
)

// GetNfsGlobalSettings retrieve nfs global settings. Version 14 of the API adds the NFSv4 minor versions.
func GetNfsGlobalSettings(ctx context.Context, client *client.Client) (*powerscale.V14NfsSettingsGlobal, error) {
	nfsGlobalSettings, _, err := client.PscaleOpenAPIClient.ProtocolsApi.GetProtocolsv14NfsSettingsGlobal(ctx).Execute()
	return nfsGlobalSettings, err
}

// UpdateNfsGlobalSettings update nfs global settings.
func UpdateNfsGlobalSettings(ctx context.Context, client *client.Client, settings powerscale.V14NfsSettingsGlobalSettings) error {
	wasRunning := true
	if settings.Service != nil && *settings.Service {
		if current, err := GetNfsGlobalSettings(ctx, client); err == nil && current.Settings != nil {
			wasRunning = current.Settings.GetService()
		}
	}
	_, err := client.PscaleOpenAPIClient.ProtocolsApi.UpdateProtocolsv14NfsSettingsGlobal(ctx).V14NfsSettingsGlobal(settings).Execute()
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
		{"nfsv40_enabled", plan.Nfsv40Enabled, actual.Nfsv40Enabled},
		{"nfsv41_enabled", plan.Nfsv41Enabled, actual.Nfsv41Enabled},
		{"nfsv42_enabled", plan.Nfsv42Enabled, actual.Nfsv42Enabled},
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

// KeepNfsv4MinorVersions drops nfsv4_enabled from a request that sets an NFSv4 minor version: OneFS applies
// nfsv4_enabled to every minor version, even those given in the same request (measured on 9.16).
func KeepNfsv4MinorVersions(settings *powerscale.V14NfsSettingsGlobalSettings) {
	if settings.Nfsv40Enabled != nil || settings.Nfsv41Enabled != nil || settings.Nfsv42Enabled != nil {
		settings.Nfsv4Enabled = nil
	}
}

// Nfsv4SetsMinorVersions reports whether nfsv4_enabled is configured, known, without any minor version: it then
// stands for all three.
func Nfsv4SetsMinorVersions(config models.NfsGlobalSettingsModel) bool {
	return !config.Nfsv4Enabled.IsNull() && !config.Nfsv4Enabled.IsUnknown() &&
		config.Nfsv40Enabled.IsNull() && config.Nfsv41Enabled.IsNull() && config.Nfsv42Enabled.IsNull()
}

// Nfsv4ConfigConflict explains why nfsv4_enabled cannot be configured next to the NFSv4 minor versions, or
// returns "". It may stay next to all three (as import generates the configuration) when it is true exactly
// when one of them is, which is how OneFS reports it. Unknown values are left to the apply.
func Nfsv4ConfigConflict(config models.NfsGlobalSettingsModel) string {
	if config.Nfsv4Enabled.IsNull() || config.Nfsv4Enabled.IsUnknown() {
		return ""
	}
	minors := []types.Bool{config.Nfsv40Enabled, config.Nfsv41Enabled, config.Nfsv42Enabled}
	set, anyOn := 0, false
	for _, m := range minors {
		if m.IsUnknown() {
			return ""
		}
		if !m.IsNull() {
			set++
			anyOn = anyOn || m.ValueBool()
		}
	}
	switch {
	case set == 0:
		return ""
	case set < 3:
		return "nfsv4_enabled applies to every NFSv4 minor version: set either nfsv4_enabled alone, or the minor " +
			"versions (nfsv40_enabled, nfsv41_enabled, nfsv42_enabled) without it."
	case config.Nfsv4Enabled.ValueBool() != anyOn:
		return fmt.Sprintf("nfsv4_enabled = %t disagrees with the minor versions: OneFS reports NFSv4 as enabled "+
			"when at least one minor version is. Remove nfsv4_enabled or set it to %t.", config.Nfsv4Enabled.ValueBool(), anyOn)
	}
	return ""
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
