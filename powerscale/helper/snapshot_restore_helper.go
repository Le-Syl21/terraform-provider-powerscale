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
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"terraform-provider-powerscale/client"
	"terraform-provider-powerscale/powerscale/constants"
	"terraform-provider-powerscale/powerscale/models"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// CreateSnapshotRestoreJob creates a job.
func CreateSnapshotRestoreJob(ctx context.Context, client *client.Client, jobPayload powerscale.V10JobJob) (*powerscale.Createv1JobJobResponse, error) {
	response, _, err := client.PscaleOpenAPIClient.JobApi.CreateJobv10JobJob(ctx).V10JobJob(jobPayload).Execute()
	return response, err
}

// GetSnapshotRestoreJob gets job details.
func GetSnapshotRestoreJob(ctx context.Context, client *client.Client, jobID string) (*powerscale.V10JobJobExtended, error) {
	response, _, err := client.PscaleOpenAPIClient.JobApi.GetJobv7JobJob(ctx, jobID).Execute()
	if err != nil {
		return nil, err
	}
	return &response.Jobs[0], err
}

// CopyDirectory copies a directory from the source to the destination.
func CopyDirectory(ctx context.Context, client *client.Client, directoryParams models.DirectoryModel) (*powerscale.CopyErrors, error) {
	copyParam := client.PscaleOpenAPIClient.NamespaceApi.CopyDirectory(ctx, directoryParams.Destination.ValueString())
	copyParam = copyParam.Merge(directoryParams.Merge.ValueBool())
	copyParam = copyParam.Overwrite(directoryParams.Overwrite.ValueBool())
	copyParam = copyParam.Continue_(directoryParams.Continue.ValueBool())
	copyParam = copyParam.XIsiIfsCopySource(directoryParams.Source.ValueString())
	tflog.Info(ctx, fmt.Sprintf("copying directory from source %v to destination %v", directoryParams.Source.ValueString(), directoryParams.Destination.ValueString()))
	response, _, err := copyParam.Execute()
	return response, err
}

// CopyFile copies a file from the source to the destination.
func CopyFile(ctx context.Context, client *client.Client, fileParams models.FileModel) (*powerscale.CopyErrors, error) {
	copyParam := client.PscaleOpenAPIClient.NamespaceApi.CopyFile(ctx, fileParams.Destination.ValueString())
	copyParam = copyParam.Overwrite(fileParams.Overwrite.ValueBool())
	copyParam = copyParam.XIsiIfsCopySource(fileParams.Source.ValueString())
	tflog.Info(ctx, fmt.Sprintf("copying file from source %v to destination %v", fileParams.Source.ValueString(), fileParams.Destination.ValueString()))
	response, _, err := copyParam.Execute()
	return response, err
}

// cloneSource returns the live path OneFS expects as the source of a clone from a snapshot: it reads the file from the
// named snapshot itself, so a path inside that snapshot (the form Dell's example shows) would be looked up twice
// ("/.snapshot/<name>/.snapshot/<name>/..." not found).
func cloneSource(source, snapshotName string) string {
	for _, root := range []string{"/namespace/ifs/", "/ifs/", "ifs/"} {
		prefix := root + ".snapshot/" + snapshotName + "/"
		if strings.HasPrefix(source, prefix) {
			return root + strings.TrimPrefix(source, prefix)
		}
	}
	return source
}

// CloneFile clones a file from the source to the destination.
func CloneFile(ctx context.Context, client *client.Client, snapshotName string, cloneParams models.CloneParamsModel) (*powerscale.CopyErrors, error) {
	clonePayload := client.PscaleOpenAPIClient.NamespaceApi.CopyFile(ctx, cloneParams.Destination.ValueString())
	clonePayload = clonePayload.Overwrite(cloneParams.Overwrite.ValueBool())
	clonePayload = clonePayload.Clone(true)
	clonePayload = clonePayload.XIsiIfsCopySource(cloneSource(cloneParams.Source.ValueString(), snapshotName))
	clonePayload = clonePayload.Snapshot(snapshotName)
	response, _, err := clonePayload.Execute()
	return response, err
}

// ManageSnapshotRestore manages the snapshot restore.
// ManageSnapshotRestore runs the restore described by plan. prior is the state of the resource before an update (nil
// at creation): it tells whether the SnapRevert domain in place was created by this resource.
func ManageSnapshotRestore(ctx context.Context, client *client.Client, plan models.SnapshotRestoreModel, prior *models.SnapshotRestoreModel) (state models.SnapshotRestoreModel, resp diag.Diagnostics) {
	state = plan

	// Check if snaprevert params are provided
	if !plan.SnapRevertParams.IsNull() {
		snapRevert, diags := snapRevertRun(ctx, client, plan, prior)
		if diags.HasError() {
			return state, diags
		}
		snapRevertObject, diags := types.ObjectValueFrom(ctx, snapRevertAttrTypes, snapRevert)
		if diags.HasError() {
			return state, diags
		}
		state.SnapRevertParams = snapRevertObject
	} else if !plan.CopyParams.IsNull() {
		var copyParams models.CopyParamsModel
		diag := plan.CopyParams.As(ctx, &copyParams, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})
		if diag.HasError() {
			return state, diag
		}

		if !copyParams.Directory.IsNull() {
			var directoryParams models.DirectoryModel
			diag = copyParams.Directory.As(ctx, &directoryParams, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})
			if diag.HasError() {
				return state, diag
			}

			copyResponse, err := CopyDirectory(ctx, client, directoryParams)
			if err != nil || copyResponse != nil {
				var message string
				errStr := constants.CopyDirectoryErrorMessage + "with error: "
				if err != nil {
					message = GetErrorString(err, errStr)
				} else {
					message = GetErrorString(errors.New(*copyResponse.CopyErrors[0].Message), errStr)
				}

				resp.AddError(
					fmt.Sprintf("Error copying the directory with path %v", directoryParams.Source.ValueString()),
					message,
				)
				return state, resp
			}
		} else {
			var fileParams models.FileModel
			diag = copyParams.File.As(ctx, &fileParams, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})
			if diag.HasError() {
				return state, diag
			}
			copyResponse, err := CopyFile(ctx, client, fileParams)
			if err != nil || copyResponse != nil {
				var message string
				errStr := constants.CopyFileErrorMessage + "with error: "
				if err != nil {
					message = GetErrorString(err, errStr)
				} else {
					message = GetErrorString(errors.New(*copyResponse.CopyErrors[0].Message), errStr)
				}

				resp.AddError(
					fmt.Sprintf("Error copying the file with path %v", fileParams.Source.ValueString()),
					message,
				)
				return state, resp
			}
		}
	} else {
		var cloneParams models.CloneParamsModel
		diag := plan.CloneParams.As(ctx, &cloneParams, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})
		if diag.HasError() {
			return state, diag
		}

		// Get Snapshot details if ID is provided
		response, err := GetSpecificSnapshot(ctx, client, cloneParams.SnapID.String(), "")
		if err != nil {
			errStr := constants.ReadSnapshotErrorMessage + "with error: "
			message := GetErrorString(err, errStr)
			resp.AddError(
				fmt.Sprintf("Error getting the snapshot with id %v", cloneParams.SnapID.String()),
				message,
			)
			return state, resp
		}

		cloneResponse, err := CloneFile(ctx, client, response.Name, cloneParams)
		if err != nil || cloneResponse != nil {
			var message string
			errStr := constants.CloneFileErrorMessage + "with error: "
			if err != nil {
				message = GetErrorString(err, errStr)
			} else {
				message = GetErrorString(errors.New(*cloneResponse.CopyErrors[0].Message), errStr)
			}

			resp.AddError(
				fmt.Sprintf("Error cloning the file with path %v", cloneParams.Source.ValueString()),
				message,
			)
			return state, resp
		}
	}
	state.ID = types.StringValue("snapshot_restore")
	return state, nil
}

// snapRevertAttrTypes are the attribute types of snaprevert_params.
var snapRevertAttrTypes = map[string]attr.Type{
	"allow_dup":           types.BoolType,
	"snapshot_id":         types.Int32Type,
	"job_id":              types.Int32Type,
	"domain_root":         types.StringType,
	"domain_created":      types.BoolType,
	"pre_revert_expires":  types.StringType,
	"pre_revert_snapshot": types.StringType,
}

// expirePeriods are the retentions pre_revert_expires accepts, in seconds (0 never expires).
var expirePeriods = map[string]int64{"Never": 0, "1 Day": 86400, "1 Week": 86400 * 7, "1 Month": 86400 * 30}

// preRevertSnapshots lists the snapshots OneFS took before reverting the snapshot named name
// (<name>.pre_revert.<epoch>), by id.
func preRevertSnapshots(ctx context.Context, client *client.Client, name string) (map[int32]powerscale.V1SnapshotSnapshotExtended, error) {
	all, err := GetAllSnapshots(ctx, client, &models.SnapshotDataSourceModel{})
	if err != nil {
		return nil, err
	}
	found := map[int32]powerscale.V1SnapshotSnapshotExtended{}
	for _, snapshot := range all {
		if strings.HasPrefix(snapshot.Name, name+".pre_revert.") {
			found[snapshot.Id] = snapshot
		}
	}
	return found, nil
}

// setPreRevertExpiry makes the snapshot taken before a revert expire retention after it was taken. That snapshot
// holds the data the revert overwrote: it is kept for a while in case the revert went wrong, never deleted. Without
// retention it is left as OneFS made it (it never expires).
func setPreRevertExpiry(ctx context.Context, client *client.Client, snapshot powerscale.Createv1SnapshotSnapshotResponse, retention string) error {
	if retention == "" {
		return nil
	}
	var expires int32
	if period := expirePeriods[retention]; period > 0 {
		at := int64(snapshot.Created) + period
		if at > math.MaxInt32 {
			return fmt.Errorf("expiry of snapshot %s out of range", snapshot.Name)
		}
		expires = int32(at) // #nosec G115 --- checked above
	}
	if expires == snapshot.Expires {
		return nil
	}
	return ModifySnapshot(ctx, client, strconv.Itoa(int(snapshot.Id)), powerscale.V1SnapshotSnapshotExtendedExtended{Expires: &expires}, "")
}

// keepsRevert tells whether the plan only changes the retention of the snapshot taken before the revert: the revert
// itself is not run again then.
func keepsRevert(plan, before models.SnapRevertParamsModel, prior *models.SnapshotRestoreModel) bool {
	return prior != nil && prior.CopyParams.IsNull() && prior.CloneParams.IsNull() &&
		!before.JobID.IsNull() && plan.SnapID.Equal(before.SnapID) && plan.AllowDup.Equal(before.AllowDup)
}

// jobPollInterval is the pause between two reads of a running job, or two attempts at starting one while another
// job of the same type runs (OneFS runs one job of a type at a time unless allow_dup is set).
var jobPollInterval = 5 * time.Second

// snapRevertRun reverts the snapshot: it makes sure a SnapRevert domain covers the snapshot root (the DomainMark job,
// which OneFS needs before a SnapRevert job), then runs the SnapRevert job to its end.
func snapRevertRun(ctx context.Context, client *client.Client, plan models.SnapshotRestoreModel, prior *models.SnapshotRestoreModel) (snapRevert models.SnapRevertParamsModel, resp diag.Diagnostics) {
	resp.Append(plan.SnapRevertParams.As(ctx, &snapRevert, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
	if resp.HasError() {
		return snapRevert, resp
	}
	var before models.SnapRevertParamsModel
	if prior != nil && !prior.SnapRevertParams.IsNull() {
		resp.Append(prior.SnapRevertParams.As(ctx, &before, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
		if resp.HasError() {
			return snapRevert, resp
		}
	}

	if keepsRevert(snapRevert, before, prior) {
		before.PreRevertExpires = snapRevert.PreRevertExpires
		if name := before.PreRevertSnapshot.ValueString(); name != "" {
			snapshot, err := GetSpecificSnapshot(ctx, client, name, "")
			if err != nil {
				resp.AddWarning("Snapshot taken before the revert not found",
					fmt.Sprintf("Its retention is not changed: %s", GetErrorString(err, "")))
			} else if err := setPreRevertExpiry(ctx, client, snapshot, before.PreRevertExpires.ValueString()); err != nil {
				resp.AddError("Error setting the expiry of the snapshot taken before the revert", GetErrorString(err, ""))
				return snapRevert, resp
			}
		}
		return before, resp
	}

	snapshot, err := GetSpecificSnapshot(ctx, client, snapRevert.SnapID.String(), "")
	if err != nil {
		resp.AddError(fmt.Sprintf("Error getting the snapshot with id %v", snapRevert.SnapID.String()),
			GetErrorString(err, constants.ReadSnapshotErrorMessage+" with error: "))
		return snapRevert, resp
	}
	root := snapshot.Path

	created, err := MarkSnapRevertDomain(ctx, client, root, snapRevert.AllowDup.ValueBoolPointer())
	if err != nil {
		resp.AddError("Error creating the SnapRevert domain", err.Error())
		return snapRevert, resp
	}
	// a domain this resource created earlier on the same root stays its own
	if !created && before.DomainRoot.ValueString() == root && before.DomainCreated.ValueBool() {
		created = true
	}

	previous, listErr := preRevertSnapshots(ctx, client, snapshot.Name)

	jobID, err := runJob(ctx, client, powerscale.V10JobJob{
		Type:     "SnapRevert",
		AllowDup: snapRevert.AllowDup.ValueBoolPointer(),
		SnaprevertParams: &powerscale.V1JobJobSnaprevertParams{
			Snapid: snapRevert.SnapID.ValueInt32(),
		},
	})
	if err != nil {
		resp.AddError("Error reverting the snapshot", err.Error())
		if created {
			resp.AddWarning("SnapRevert domain left in place",
				fmt.Sprintf("The SnapRevert domain created on %s for this restore is not removed.", root))
		}
		return snapRevert, resp
	}

	// the restore moved to another root: remove the domain it had created on the former one
	if before.DomainCreated.ValueBool() && before.DomainRoot.ValueString() != "" && before.DomainRoot.ValueString() != root {
		if err := DeleteSnapRevertDomain(ctx, client, before.DomainRoot.ValueString()); err != nil {
			resp.AddWarning("Former SnapRevert domain not removed",
				fmt.Sprintf("The SnapRevert domain this resource created on %s could not be removed: %s", before.DomainRoot.ValueString(), err))
		}
	}

	snapRevert.PreRevertSnapshot = types.StringNull()
	var taken *powerscale.V1SnapshotSnapshotExtended
	current, err := preRevertSnapshots(ctx, client, snapshot.Name)
	if listErr == nil && err == nil {
		for id, s := range current {
			if _, old := previous[id]; !old && (taken == nil || id > taken.Id) {
				s := s
				taken = &s
			}
		}
	}
	if taken == nil {
		resp.AddWarning("Snapshot taken before the revert not found",
			fmt.Sprintf("OneFS takes a snapshot named %s.pre_revert.<epoch> before reverting; it is not recorded and its expiry is not set.", snapshot.Name))
	} else {
		snapRevert.PreRevertSnapshot = types.StringValue(taken.Name)
		if err := setPreRevertExpiry(ctx, client, powerscale.Createv1SnapshotSnapshotResponse{Id: taken.Id, Name: taken.Name, Created: taken.Created, Expires: taken.Expires}, snapRevert.PreRevertExpires.ValueString()); err != nil {
			resp.AddWarning("Expiry of the snapshot taken before the revert not set",
				fmt.Sprintf("%s never expires: %s", taken.Name, GetErrorString(err, "")))
		}
	}

	snapRevert.JobID = types.Int32Value(jobID)
	snapRevert.DomainRoot = types.StringValue(root)
	snapRevert.DomainCreated = types.BoolValue(created)
	return snapRevert, resp
}

// MarkSnapRevertDomain creates a SnapRevert domain on root and reports whether it did; an existing domain is kept as
// it is (created is false), so that destroying the restore never removes a domain it did not make.
func MarkSnapRevertDomain(ctx context.Context, client *client.Client, root string, allowDup *bool) (created bool, err error) {
	_, err = runJob(ctx, client, powerscale.V10JobJob{
		Type:     "DomainMark",
		AllowDup: allowDup,
		DomainmarkParams: &powerscale.V1JobJobDomainmarkParams{
			Type: "SnapRevert",
			Root: root,
		},
	})
	if err == nil {
		return true, nil
	}
	var jobErr *JobFailedError
	if errors.As(err, &jobErr) && strings.Contains(jobErr.Errors, "domain already exists") {
		tflog.Info(ctx, fmt.Sprintf("SnapRevert domain already present on %s: %s", root, jobErr.Errors))
		return false, nil
	}
	return false, err
}

// DeleteSnapRevertDomain removes the SnapRevert domain on root.
func DeleteSnapRevertDomain(ctx context.Context, client *client.Client, root string) error {
	remove := true
	_, err := runJob(ctx, client, powerscale.V10JobJob{
		Type: "DomainMark",
		DomainmarkParams: &powerscale.V1JobJobDomainmarkParams{
			Delete: &remove,
			Type:   "SnapRevert",
			Root:   root,
		},
	})
	return err
}

// JobFailedError is a job that ended in another state than succeeded; Errors is the error list of its report,
// the only place OneFS tells why (for example "SyncIQ is disabled in mcp" for a DomainMark job).
type JobFailedError struct {
	ID     int32
	Type   string
	State  string
	Errors string
}

func (e *JobFailedError) Error() string {
	msg := fmt.Sprintf("%s job %d ended in state %s", e.Type, e.ID, e.State)
	if e.Errors != "" {
		msg += ": " + e.Errors
	}
	return msg
}

// runJob starts a job and waits for its end. While another job of the same type runs, OneFS refuses the new one
// with 409 "already running or queued": the start is retried until the context ends.
func runJob(ctx context.Context, client *client.Client, payload powerscale.V10JobJob) (int32, error) {
	var created *powerscale.Createv1JobJobResponse
	for {
		var err error
		created, err = CreateSnapshotRestoreJob(ctx, client, payload)
		if err == nil {
			break
		}
		message := GetErrorString(err, "")
		if !strings.Contains(message, "already running or queued") {
			return 0, fmt.Errorf("could not start the %s job: %s", payload.Type, message)
		}
		tflog.Info(ctx, fmt.Sprintf("a %s job is already running, waiting to start ours", payload.Type))
		if err := sleepCtx(ctx, jobPollInterval); err != nil {
			return 0, fmt.Errorf("could not start the %s job: %s (%w)", payload.Type, message, err)
		}
	}
	return created.Id, waitJob(ctx, client, created.Id, payload.Type)
}

// waitJob waits until the job reaches a final state; any other final state than succeeded is a JobFailedError.
func waitJob(ctx context.Context, client *client.Client, id int32, jobType string) error {
	strID := strconv.Itoa(int(id))
	for {
		job, err := GetSnapshotRestoreJob(ctx, client, strID)
		if err != nil {
			return fmt.Errorf("could not read %s job %d: %s", jobType, id, GetErrorString(err, ""))
		}
		switch job.State {
		case "succeeded":
			return nil
		case "failed", "cancelled_user", "cancelled_system", "unknown":
			return &JobFailedError{ID: id, Type: jobType, State: job.State, Errors: jobErrors(ctx, client, id)}
		}
		if err := sleepCtx(ctx, jobPollInterval); err != nil {
			return fmt.Errorf("%s job %d still %s: %w", jobType, id, job.State, err)
		}
	}
}

// jobErrors returns the error list of the job report (empty when there is none or it cannot be read).
func jobErrors(ctx context.Context, client *client.Client, id int32) string {
	reports, _, err := client.PscaleOpenAPIClient.JobApi.GetJobv7JobReports(ctx).JobId(id).Key("Error list").Execute()
	if err != nil || reports == nil {
		return ""
	}
	var list []string
	for _, report := range reports.Reports {
		value := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(report.Value), "["), "]"))
		if value != "" {
			list = append(list, value)
		}
	}
	return strings.Join(list, "; ")
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// DeleteSnaprevertDomain removes the SnapRevert domain the restore created, and only that one: a domain that was
// already there (made by an administrator, a filesystem or another restore) is left in place. It does not need the
// snapshot anymore.
func DeleteSnaprevertDomain(ctx context.Context, client *client.Client, state models.SnapshotRestoreModel) (resp diag.Diagnostics) {
	var snapRevert models.SnapRevertParamsModel
	resp.Append(state.SnapRevertParams.As(ctx, &snapRevert, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
	if resp.HasError() || !snapRevert.DomainCreated.ValueBool() || snapRevert.DomainRoot.ValueString() == "" {
		return resp
	}
	if err := DeleteSnapRevertDomain(ctx, client, snapRevert.DomainRoot.ValueString()); err != nil {
		resp.AddError("Error while deleting snaprevert domain", err.Error())
	}
	return resp
}
