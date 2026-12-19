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
	powerscale "dell/powerscale-go-client"
	"fmt"
	"net/http"
	"terraform-provider-powerscale/client"
	"time"
)

// GetSyncIQReplicationJob get syncIQ replication job.
func GetSyncIQReplicationJob(ctx context.Context, client *client.Client, jobID string) (*powerscale.V1SyncJobsExtended, *http.Response, error) {
	resp, httpResp, err := client.PscaleOpenAPIClient.SyncApi.GetSyncv1SyncJob(ctx, jobID).Execute()
	if err != nil {
		return nil, httpResp, err
	}
	return resp, httpResp, err
}

// CreateSyncIQReplicationJob create syncIQ replication job.
func CreateSyncIQReplicationJob(ctx context.Context, client *client.Client, job powerscale.V1SyncJob) (string, error) {
	if job.Action != nil && *job.Action == "run" {
		job.Action = nil
	}
	resp, _, err := client.PscaleOpenAPIClient.SyncApi.CreateSyncv1SyncJob(ctx).V1SyncJob(job).Execute()
	if err != nil {
		return "", err
	}
	return resp.Id, nil
}

// UpdateSyncIQReplicationJob update syncIQ replication job.
func UpdateSyncIQReplicationJob(ctx context.Context, client *client.Client, jobID string, job powerscale.V1SyncJobExtendedExtended) (*http.Response, error) {
	resp, err := client.PscaleOpenAPIClient.SyncApi.UpdateSyncv1SyncJob(ctx, jobID).V1SyncJob(job).Execute()
	if err != nil {
		return resp, err
	}
	return resp, nil
}

// DeleteSyncIQReplicationJob delete syncIQ replication job.
func DeleteSyncIQReplicationJob(ctx context.Context, client *client.Client, jobID string) error {
	deleteJob := powerscale.V1SyncJobExtendedExtended{
		State: "canceled",
	}
	resp, err := UpdateSyncIQReplicationJob(ctx, client, jobID, deleteJob)
	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil // already deleted
	}
	if err != nil {
		return err
	}
	return waitSyncIQReplicationJobGone(ctx, client, jobID)
}

// syncIQJobCancelWait bounds the wait for a canceled job to stop.
var syncIQJobCancelWait = 5 * time.Minute

// waitSyncIQReplicationJobGone waits for a canceled job to stop. OneFS cancels in the background, and refuses to
// delete the policy of a job that still runs ("has an active job and cannot be deleted").
func waitSyncIQReplicationJobGone(ctx context.Context, client *client.Client, jobID string) error {
	deadline := time.Now().Add(syncIQJobCancelWait)
	for {
		_, httpResp, err := GetSyncIQReplicationJob(ctx, client, jobID)
		if httpResp != nil && httpResp.StatusCode == http.StatusNotFound {
			return nil
		}
		if err != nil {
			return err
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("the job of policy %s is still running %s after it was canceled", jobID, syncIQJobCancelWait)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(3 * time.Second):
		}
	}
}

// syncIQJobStateWait bounds the wait for a paused or resumed job to reach its new state.
var syncIQJobStateWait = 2 * time.Minute

// SetSyncIQReplicationJobState pauses or resumes a job and waits until OneFS reports the new state. OneFS applies
// the request in the background, and drops it when the job has not really started yet (it is listed as running
// while the scheduler starts it): the request is sent again every 10 s until the job reaches the state. A job that
// ends meanwhile (404) is not an error.
func SetSyncIQReplicationJobState(ctx context.Context, client *client.Client, jobID, want string) error {
	deadline := time.Now().Add(syncIQJobStateWait)
	var sent time.Time
	for {
		if time.Since(sent) >= 10*time.Second {
			resp, err := UpdateSyncIQReplicationJob(ctx, client, jobID, powerscale.V1SyncJobExtendedExtended{State: want})
			if resp != nil && resp.StatusCode == http.StatusNotFound && !sent.IsZero() {
				return nil
			}
			if err != nil {
				return err
			}
			sent = time.Now()
		}
		jobs, httpResp, err := GetSyncIQReplicationJob(ctx, client, jobID)
		if httpResp != nil && httpResp.StatusCode == http.StatusNotFound {
			return nil
		}
		if err != nil {
			return err
		}
		got := ""
		if len(jobs.Jobs) > 0 {
			got = jobs.Jobs[0].State
		}
		if got == want {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("the job of policy %s is %q, still not %q after %s", jobID, got, want, syncIQJobStateWait)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
}
