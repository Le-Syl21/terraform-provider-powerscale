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
	"encoding/json"
	"fmt"
	"terraform-provider-powerscale/client"
	"terraform-provider-powerscale/powerscale/models"
)

// The snapshots and snapshot schedules of an access zone. OneFS 9.16 made them zone-aware: once a zone has
// snapshot_zone_aware set, an administrator of the System zone can only reach them through the 9.16 API with the
// zone given (the earlier API refuses a path inside the zone, and does not see its snapshots); an administrator
// connected to the zone itself reaches them through either API. The provider keeps the earlier API without a zone.

// CheckSnapshotZone returns an error when a zone is given to a cluster older than OneFS 9.16.
func CheckSnapshotZone(client *client.Client, zone string) error {
	if zone == "" {
		return nil
	}
	aware, err := zoneAwareRelease(client)
	if err != nil {
		return err
	}
	if !aware {
		return fmt.Errorf("snapshots by access zone need OneFS 9.16 or later (zone %q)", zone)
	}
	return nil
}

// snapshotZoneAPI reports whether a call must go through the OneFS 9.16 API, with the zone.
func snapshotZoneAPI(client *client.Client, zone string) bool {
	return quotaZoneAPI(client, zone)
}

// convertJSON copies in to out through JSON: the 9.16 snapshot types carry the same fields, with the same JSON names,
// as the earlier ones the provider works with.
func convertJSON(in, out interface{}) error {
	body, err := json.Marshal(in)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, out)
}

// DeleteSnapshot deletes a snapshot, in the given zone.
func DeleteSnapshot(ctx context.Context, client *client.Client, id, zone string) error {
	if snapshotZoneAPI(client, zone) {
		_, err := client.PscaleOpenAPIClient.SnapshotApi.DeleteSnapshotv27SnapshotSnapshot(ctx, id).Zone(zone).Execute()
		return err
	}
	_, err := client.PscaleOpenAPIClient.SnapshotApi.DeleteSnapshotv1SnapshotSnapshot(ctx, id).Execute()
	return err
}

// DeleteSnapshotSchedule deletes a snapshot schedule, in the given zone.
func DeleteSnapshotSchedule(ctx context.Context, client *client.Client, id, zone string) error {
	if snapshotZoneAPI(client, zone) {
		_, err := client.PscaleOpenAPIClient.SnapshotApi.DeleteSnapshotv27SnapshotSchedule(ctx, id).Zone(zone).Execute()
		return err
	}
	_, err := client.PscaleOpenAPIClient.SnapshotApi.DeleteSnapshotv1SnapshotSchedule(ctx, id).Execute()
	return err
}

func createSnapshotInZone(ctx context.Context, client *client.Client, body powerscale.V1SnapshotSnapshot, zone string) (*powerscale.Createv1SnapshotSnapshotResponse, error) {
	var zoneBody powerscale.V27SnapshotSnapshotCreateParams
	if err := convertJSON(body, &zoneBody); err != nil {
		return nil, err
	}
	created, _, err := client.PscaleOpenAPIClient.SnapshotApi.CreateSnapshotv27SnapshotSnapshot(ctx).V27SnapshotSnapshot(zoneBody).Zone(zone).Execute()
	if err != nil {
		return nil, err
	}
	var result powerscale.Createv1SnapshotSnapshotResponse
	return &result, convertJSON(created, &result)
}

func getSnapshotInZone(ctx context.Context, client *client.Client, id, zone string) (powerscale.Createv1SnapshotSnapshotResponse, error) {
	var snap powerscale.Createv1SnapshotSnapshotResponse
	result, _, err := client.PscaleOpenAPIClient.SnapshotApi.GetSnapshotv27SnapshotSnapshot(ctx, id).Zone(zone).Execute()
	if err != nil {
		return snap, err
	}
	if len(result.Snapshots) > 0 {
		err = convertJSON(result.Snapshots[0], &snap)
	}
	return snap, err
}

func modifySnapshotInZone(ctx context.Context, client *client.Client, id string, edit powerscale.V1SnapshotSnapshotExtendedExtended, zone string) error {
	var zoneEdit powerscale.V27SnapshotSnapshot
	if err := convertJSON(edit, &zoneEdit); err != nil {
		return err
	}
	_, err := client.PscaleOpenAPIClient.SnapshotApi.UpdateSnapshotv27SnapshotSnapshot(ctx, id).V27SnapshotSnapshot(zoneEdit).Zone(zone).Execute()
	return err
}

func createSnapshotScheduleInZone(ctx context.Context, client *client.Client, body powerscale.V1SnapshotSchedule, zone string) (*powerscale.Createv1SnapshotScheduleResponse, error) {
	var zoneBody powerscale.V27SnapshotScheduleCreateParams
	if err := convertJSON(body, &zoneBody); err != nil {
		return nil, err
	}
	created, _, err := client.PscaleOpenAPIClient.SnapshotApi.CreateSnapshotv27SnapshotSchedule(ctx).V27SnapshotSchedule(zoneBody).Zone(zone).Execute()
	if err != nil {
		return nil, err
	}
	var result powerscale.Createv1SnapshotScheduleResponse
	return &result, convertJSON(created, &result)
}

func getSnapshotScheduleInZone(ctx context.Context, client *client.Client, id, zone string) (powerscale.V1SnapshotScheduleExtendedExtendedExtended, error) {
	var ss powerscale.V1SnapshotScheduleExtendedExtendedExtended
	result, _, err := client.PscaleOpenAPIClient.SnapshotApi.GetSnapshotv27SnapshotSchedule(ctx, id).Zone(zone).Execute()
	if err != nil {
		return ss, err
	}
	if len(result.Schedules) > 0 {
		err = convertJSON(result.Schedules[0], &ss)
	}
	return ss, err
}

func updateSnapshotScheduleInZone(ctx context.Context, client *client.Client, id string, edit powerscale.V1SnapshotScheduleExtendedExtended, zone string) error {
	var zoneEdit powerscale.V27SnapshotSchedule
	if err := convertJSON(edit, &zoneEdit); err != nil {
		return err
	}
	_, err := client.PscaleOpenAPIClient.SnapshotApi.UpdateSnapshotv27SnapshotSchedule(ctx, id).V27SnapshotSchedule(zoneEdit).Zone(zone).Execute()
	return err
}

func listSnapshotsInZone(ctx context.Context, client *client.Client, filter *models.SnapshotFilterType) ([]powerscale.V1SnapshotSnapshotExtended, error) {
	list := func() powerscale.ApiListSnapshotv27SnapshotSnapshotsRequest {
		req := client.PscaleOpenAPIClient.SnapshotApi.ListSnapshotv27SnapshotSnapshots(ctx).Zone(filter.Zone.ValueString())
		if !filter.Sort.IsNull() {
			req = req.Sort(filter.Sort.ValueString())
		}
		if !filter.Dir.IsNull() {
			req = req.Dir(filter.Dir.ValueString())
		}
		if !filter.Limit.IsNull() {
			req = req.Limit(filter.Limit.ValueInt32())
		}
		if !filter.Schedule.IsNull() {
			req = req.Schedule(filter.Schedule.ValueString())
		}
		if !filter.State.IsNull() {
			req = req.State(filter.State.ValueString())
		}
		if !filter.Type.IsNull() {
			req = req.Type_(filter.Type.ValueString())
		}
		return req
	}
	var snapshots []powerscale.V1SnapshotSnapshotExtended
	req := list()
	for {
		page, _, err := req.Execute()
		if err != nil {
			return snapshots, err
		}
		var items []powerscale.V1SnapshotSnapshotExtended
		if err := convertJSON(page.Snapshots, &items); err != nil {
			return snapshots, err
		}
		snapshots = append(snapshots, items...)
		if page.Resume == nil || *page.Resume == "" || !filter.Limit.IsNull() {
			return snapshots, nil
		}
		// a resume token carries the query: it is sent alone, with the zone
		req = client.PscaleOpenAPIClient.SnapshotApi.ListSnapshotv27SnapshotSnapshots(ctx).Zone(filter.Zone.ValueString()).Resume(*page.Resume)
	}
}

func listSnapshotSchedulesInZone(ctx context.Context, client *client.Client, filter *models.SnapshotScheduleFilter) ([]powerscale.V1SnapshotScheduleExtended, error) {
	req := client.PscaleOpenAPIClient.SnapshotApi.ListSnapshotv27SnapshotSchedules(ctx).Zone(filter.Zone.ValueString())
	if !filter.Sort.IsNull() {
		req = req.Sort(filter.Sort.ValueString())
	}
	if !filter.Dir.IsNull() {
		req = req.Dir(filter.Dir.ValueString())
	}
	if !filter.Limit.IsNull() {
		req = req.Limit(filter.Limit.ValueInt32())
	}
	var schedules []powerscale.V1SnapshotScheduleExtended
	for {
		page, _, err := req.Execute()
		if err != nil {
			return schedules, err
		}
		var items []powerscale.V1SnapshotScheduleExtended
		if err := convertJSON(page.Schedules, &items); err != nil {
			return schedules, err
		}
		schedules = append(schedules, items...)
		if page.Resume == nil || *page.Resume == "" || !filter.Limit.IsNull() {
			return schedules, nil
		}
		req = client.PscaleOpenAPIClient.SnapshotApi.ListSnapshotv27SnapshotSchedules(ctx).Zone(filter.Zone.ValueString()).Resume(*page.Resume)
	}
}
