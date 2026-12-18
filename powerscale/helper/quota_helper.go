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

package helper

import (
	"context"
	powerscale "dell/powerscale-go-client"
	"encoding/json"
	"fmt"
	"terraform-provider-powerscale/client"
	"terraform-provider-powerscale/powerscale/models"
)

// CreateQuota creates quota.
func CreateQuota(ctx context.Context, client *client.Client, quota powerscale.V12QuotaQuota, zone string) (*powerscale.CreateResponse, error) {
	param := client.PscaleOpenAPIClient.QuotaApi.CreateQuotav12QuotaQuota(ctx).V12QuotaQuota(quota)
	if zone != "" {
		param = param.Zone(zone)
	}
	response, _, err := param.Execute()
	return response, err
}

// GetQuota gets quota.
func GetQuota(ctx context.Context, client *client.Client, quotaID string, zone string) (*powerscale.V12QuotaQuotasExtended, error) {
	param := client.PscaleOpenAPIClient.QuotaApi.GetQuotav12QuotaQuota(ctx, quotaID)
	if zone != "" {
		param = param.Zone(zone)
	}
	response, _, err := param.ResolveNames(true).Execute()
	return response, err
}

// quotaZoneAPI reports whether the quotas of a zone are changed through the OneFS 9.16 API. OneFS 9.16 introduced
// zone-aware quotas: the earlier API finds the quotas of another zone for a read, but ignores the zone of an update
// or a deletion and answers "Quota not found in the specified Access Zone".
func quotaZoneAPI(client *client.Client, zone string) bool {
	if zone == "" {
		return false
	}
	version, err := client.GetOnefsVersion()
	return err == nil && !version.IsLessThan("9.16.0")
}

// putQuota sends a quota change, in the given zone.
func putQuota(ctx context.Context, client *client.Client, quotaID string, change powerscale.V12QuotaQuotaExtendedExtended, zone string) error {
	if !quotaZoneAPI(client, zone) {
		_, err := client.PscaleOpenAPIClient.QuotaApi.UpdateQuotav12QuotaQuota(ctx, quotaID).V12QuotaQuota(change).Execute()
		return err
	}
	// same fields, same JSON names
	var v27 powerscale.V27QuotaQuota
	body, err := json.Marshal(change)
	if err == nil {
		err = json.Unmarshal(body, &v27)
	}
	if err != nil {
		return err
	}
	_, err = client.PscaleOpenAPIClient.QuotaApi.UpdateQuotav27QuotaQuota(ctx, quotaID).V27QuotaQuota(v27).Zone(zone).Execute()
	return err
}

// UpdateQuota updates quota.
func UpdateQuota(ctx context.Context, client *client.Client, quotaID string, updatedQuota powerscale.V12QuotaQuotaExtendedExtended, linked bool, zone string) error {
	doLink := false
	if updatedQuota.Linked != nil && linked != *updatedQuota.Linked {
		if *updatedQuota.Linked {
			// if linking quota, need to update rest part at first
			doLink = true
		} else {
			err := LinkQuota(ctx, client, quotaID, !linked, zone)
			if err != nil {
				return err
			}
		}
	}
	updatedQuota.Linked = nil
	err := putQuota(ctx, client, quotaID, updatedQuota, zone)
	if err != nil {
		return err
	}
	if doLink {
		err = LinkQuota(ctx, client, quotaID, !linked, zone)
	}
	return err
}

// LinkQuota link or unlink quota.
func LinkQuota(ctx context.Context, client *client.Client, quotaID string, linked bool, zone string) error {
	return putQuota(ctx, client, quotaID, powerscale.V12QuotaQuotaExtendedExtended{Linked: &linked}, zone)
}

// DeleteQuota deletes quota.
func DeleteQuota(ctx context.Context, client *client.Client, quotaID string, zone string) error {
	if quotaZoneAPI(client, zone) {
		_, err := client.PscaleOpenAPIClient.QuotaApi.DeleteQuotav27QuotaQuota(ctx, quotaID).Zone(zone).Execute()
		return err
	}
	_, err := client.PscaleOpenAPIClient.QuotaApi.DeleteQuotav12QuotaQuota(ctx, quotaID).Execute()
	return err
}

// ListQuotas list Quota entities.
func ListQuotas(ctx context.Context, client *client.Client, quotaFilter *models.QuotaDatasourceFilter) ([]powerscale.V12QuotaQuotaExtended, error) {
	listQuotaParam := client.PscaleOpenAPIClient.QuotaApi.ListQuotav12QuotaQuotas(ctx)
	if quotaFilter != nil {
		if !quotaFilter.Type.IsNull() {
			listQuotaParam = listQuotaParam.Type_(quotaFilter.Type.ValueString())
		}
		if !quotaFilter.Path.IsNull() {
			listQuotaParam = listQuotaParam.Path(quotaFilter.Path.ValueString())
		}
		if !quotaFilter.Zone.IsNull() {
			listQuotaParam = listQuotaParam.Zone(quotaFilter.Zone.ValueString())
		}
		if !quotaFilter.Enforced.IsNull() {
			listQuotaParam = listQuotaParam.Enforced(quotaFilter.Enforced.ValueBool())
		}
		if !quotaFilter.Exceeded.IsNull() {
			listQuotaParam = listQuotaParam.Exceeded(quotaFilter.Exceeded.ValueBool())
		}
		if !quotaFilter.IncludeSnapshots.IsNull() {
			listQuotaParam = listQuotaParam.IncludeSnapshots(quotaFilter.IncludeSnapshots.ValueBool())
		}
		if !quotaFilter.Persona.IsNull() {
			listQuotaParam = listQuotaParam.Persona(quotaFilter.Persona.ValueString())
		}
		if !quotaFilter.RecursePathChildren.IsNull() {
			listQuotaParam = listQuotaParam.RecursePathChildren(quotaFilter.RecursePathChildren.ValueBool())
		}
		if !quotaFilter.RecursePathParents.IsNull() {
			listQuotaParam = listQuotaParam.RecursePathParents(quotaFilter.RecursePathParents.ValueBool())
		}
		if !quotaFilter.ReportID.IsNull() {
			listQuotaParam = listQuotaParam.ReportId(quotaFilter.ReportID.ValueString())
		}
	}
	QuotasResponse, _, err := listQuotaParam.Execute()
	if err != nil {
		return nil, err
	}
	totalQuotas := QuotasResponse.Quotas
	for QuotasResponse.Resume != nil {
		resumeQuotaParam := client.PscaleOpenAPIClient.QuotaApi.ListQuotav12QuotaQuotas(ctx).Resume(*QuotasResponse.Resume)
		QuotasResponse, _, err = resumeQuotaParam.Execute()
		if err != nil {
			return totalQuotas, err
		}
		totalQuotas = append(totalQuotas, QuotasResponse.Quotas...)
	}
	return totalQuotas, nil
}

// ValidateQuotaUpdate validates if update params contain params only for creating.
func ValidateQuotaUpdate(plan models.QuotaResource, state models.QuotaResource) error {
	if !plan.Zone.IsNull() && !plan.Zone.Equal(state.Zone) && (plan.Zone.ValueString() != "System" || !state.Zone.IsNull()) {
		return fmt.Errorf("do not update field Zone")
	}
	if !plan.Path.IsNull() && !plan.Path.Equal(state.Path) {
		return fmt.Errorf("do not update field Path")
	}
	if !plan.Type.IsNull() && !plan.Type.Equal(state.Type) {
		return fmt.Errorf("do not update field Type")
	}
	if !plan.IncludeSnapshots.IsNull() && !plan.IncludeSnapshots.Equal(state.IncludeSnapshots) {
		return fmt.Errorf("do not update field IncludeSnapshots")
	}
	if !plan.Persona.IsNull() && !plan.Persona.Equal(state.Persona) {
		return fmt.Errorf("do not update field Persona.ID")
	}
	return nil
}

// IsQuotaParamInvalid Verify if the persona param is valid for the quota type. A zone is valid for every type: the
// quota path must lie within it.
func IsQuotaParamInvalid(plan models.QuotaResource) error {
	quotaType := plan.Type.ValueString()
	switch quotaType {
	case "user", "group":
		if plan.Persona.IsNull() || plan.Persona.IsUnknown() {
			return fmt.Errorf("\"persona\" is required for %s type", quotaType)
		}
	case "directory":
		if !plan.Persona.IsNull() {
			return fmt.Errorf("\"persona\" is not needed for %s type", quotaType)
		}
	case "default-directory", "default-user", "default-group":
		return nil
	default:
		return fmt.Errorf("unsupported type: %s", quotaType)
	}
	return nil
}
