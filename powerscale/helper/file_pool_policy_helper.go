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
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"terraform-provider-powerscale/client"
	"terraform-provider-powerscale/powerscale/constants"
	"terraform-provider-powerscale/powerscale/models"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

const (
	// FilePoolDefaultPolicyName specifies file pool default policy name.
	FilePoolDefaultPolicyName = "Default policy"
	// FilePoolPolicyActionSetDataAccessPatternType specifies action type for set_data_access_pattern.
	FilePoolPolicyActionSetDataAccessPatternType = "set_data_access_pattern"
	// FilePoolPolicyActionApplyDataStoragePolicyType specifies action type for apply_data_storage_policy.
	FilePoolPolicyActionApplyDataStoragePolicyType = "apply_data_storage_policy"
	// FilePoolPolicyActionApplySnapshotStoragePolicyType specifies action type for apply_snapshot_storage_policy.
	FilePoolPolicyActionApplySnapshotStoragePolicyType = "apply_snapshot_storage_policy"
	// FilePoolPolicyActionEnableCoalescerType specifies action type for enable_coalescer.
	FilePoolPolicyActionEnableCoalescerType = "enable_coalescer"
	// FilePoolPolicyActionEnablePackingType specifies action type for enable_packing.
	FilePoolPolicyActionEnablePackingType = "enable_packing"
	// FilePoolPolicyActionSetRequestedProtectionType specifies action type for set_requested_protection.
	FilePoolPolicyActionSetRequestedProtectionType = "set_requested_protection"
	// FilePoolPolicyActionSetCloudPoolPolicyType specifies action type for set_cloudpool_policy.
	FilePoolPolicyActionSetCloudPoolPolicyType = "set_cloudpool_policy"
)

// UpdateFilePoolPolicyResourceState updates resource state with what OneFS holds, actions and file matching
// pattern included, kept in the shape of the prior model (see alignActions and alignFileMatchPattern).
func UpdateFilePoolPolicyResourceState(ctx context.Context, policyModel *models.FilePoolPolicyModel, policyResponse *powerscale.V12FilepoolPolicyExtended) error {
	if policyModel.ApplyOrder.IsUnknown() || policyModel.ApplyOrder.IsNull() {
		policyModel.ApplyOrder = types.Int64Value(*policyResponse.ApplyOrder)
	}
	policyModel.Description = types.StringValue(*policyResponse.Description)
	policyModel.BirthClusterID = types.StringValue(*policyResponse.BirthClusterId)
	policyModel.ID = types.StringValue(*policyResponse.Id)
	policyModel.Name = types.StringValue(*policyResponse.Name)
	policyModel.State = types.StringValue(*policyResponse.State)
	policyModel.StateDetails = types.StringValue(*policyResponse.StateDetails)
	actions, err := parseActionParams(ctx, policyResponse.Actions)
	if err != nil {
		return err
	}
	policyModel.Actions = alignActions(actions, policyModel.Actions)
	pattern, err := parseFileMatchPattern(ctx, policyResponse.FileMatchingPattern)
	if err != nil {
		return err
	}
	policyModel.FileMatchingPattern = alignFileMatchPattern(pattern, policyModel.FileMatchingPattern)
	return nil
}

// UpdateFilePoolPolicyImportState updates resource import state.
func UpdateFilePoolPolicyImportState(ctx context.Context, policyModel *models.FilePoolPolicyModel, policyResponse *powerscale.V12FilepoolPolicyExtended) (err error) {
	policyModel.ApplyOrder = types.Int64Value(*policyResponse.ApplyOrder)
	return UpdateFilePoolPolicyResourceState(ctx, policyModel, policyResponse)
}

// UpdateFilePoolDefaultPolicyState updates resource state.
func UpdateFilePoolDefaultPolicyState(ctx context.Context, defaultPolicyModel *models.FilePoolPolicyModel, policyResponse *powerscale.V4FilepoolDefaultPolicyDefaultPolicy) (err error) {
	defaultPolicyModel.ID = types.StringValue("filepool_defaultpolicy")
	defaultPolicyModel.Description = types.StringValue("This policy applies to all files not selected by higher-priority policies.")
	defaultPolicyModel.IsDefaultPolicy = types.BoolValue(true)
	defaultPolicyModel.Name = types.StringValue(FilePoolDefaultPolicyName)
	defaultPolicyModel.ApplyOrder = types.Int64Null()
	defaultPolicyModel.BirthClusterID = types.StringNull()
	defaultPolicyModel.State = types.StringNull()
	defaultPolicyModel.StateDetails = types.StringNull()

	actions, err := parseActionParams(ctx, policyResponse.Actions)
	if err != nil {
		return
	}
	defaultPolicyModel.Actions = alignActions(actions, defaultPolicyModel.Actions)
	return
}

// UpdateFilePoolPolicyDataSourceState updates datasource state.
func UpdateFilePoolPolicyDataSourceState(ctx context.Context, policyModel *models.FilePoolPolicyDataSourceModel, policyResponse []powerscale.V12FilepoolPolicyExtended) error {
	policyModel.FilePoolPolicies = make([]models.FilePoolPolicyDetailModel, 0)
	for _, policy := range policyResponse {
		model := models.FilePoolPolicyDetailModel{
			ApplyOrder:     types.Int64Value(*policy.ApplyOrder),
			Description:    types.StringValue(*policy.Description),
			BirthClusterID: types.StringValue(*policy.BirthClusterId),
			ID:             types.StringValue(*policy.Id),
			Name:           types.StringValue(*policy.Name),
			State:          types.StringValue(*policy.State),
			StateDetails:   types.StringValue(*policy.StateDetails),
		}
		actions, err := parseActionParams(ctx, policy.Actions)
		if err != nil {
			return err
		}
		model.Actions = actions
		pattern, err := parseFileMatchPattern(ctx, policy.FileMatchingPattern)
		if err != nil {
			return err
		}
		model.FileMatchingPattern = pattern
		policyModel.FilePoolPolicies = append(policyModel.FilePoolPolicies, model)
	}
	return nil
}

// GetFilePoolDefaultPolicyDataSourceState returns default policy datasource state.
func GetFilePoolDefaultPolicyDataSourceState(ctx context.Context, client *client.Client) (defaultModel *models.FilePoolPolicyDetailModel, err error) {
	defaultPolicy, err := GetFilePoolDefaultPolicy(ctx, client)
	if err != nil {
		return
	}

	model := models.FilePoolPolicyModel{}
	if err = UpdateFilePoolDefaultPolicyState(ctx, &model, defaultPolicy); err != nil {
		return
	}
	defaultModel = &models.FilePoolPolicyDetailModel{
		Actions:             model.Actions,
		ApplyOrder:          model.ApplyOrder,
		BirthClusterID:      model.BirthClusterID,
		Description:         model.Description,
		FileMatchingPattern: model.FileMatchingPattern,
		ID:                  model.ID,
		Name:                model.Name,
		State:               model.State,
		StateDetails:        model.StateDetails,
	}
	return
}

// GetAllFilePoolPolicies returns all FilePoolPolicies.
func GetAllFilePoolPolicies(ctx context.Context, client *client.Client) (policies []powerscale.V12FilepoolPolicyExtended, err error) {
	result, _, err := client.PscaleOpenAPIClient.FilepoolApi.ListFilepoolv12FilepoolPolicies(ctx).Execute()
	if err != nil {
		errStr := constants.ReadFilePoolPolicyErrorMsg + "with error: "
		message := GetErrorString(err, errStr)
		return nil, fmt.Errorf("error listing file pool policy: %s", message)
	}
	return result.Policies, err
}

// GetFilePoolPolicy Returns the file pool policy by name.
func GetFilePoolPolicy(ctx context.Context, client *client.Client, policyName string) (*powerscale.V12FilepoolPolicyExtended, error) {
	result, _, err := client.PscaleOpenAPIClient.FilepoolApi.GetFilepoolv12FilepoolPolicy(ctx, policyName).Execute()
	if err != nil {
		errStr := constants.ReadFilePoolPolicyErrorMsg + "with error: "
		message := GetErrorString(err, errStr)
		return nil, fmt.Errorf("error getting file pool policy: %s", message)
	}
	if len(result.Policies) <= 0 {
		message := constants.ReadFilePoolPolicyErrorMsg + "with error: "
		return nil, fmt.Errorf("got empty file pool policy: %s", message)
	}
	return &result.Policies[0], err
}

// OneFS keeps the apply orders of the file pool policies contiguous, and reorders the others when a policy is
// added, moved or removed: policy create, update and delete take this lock so that they never overlap.
var filePoolPolicy sync.Mutex

// filePoolApplyOrderWait bounds the wait for the policies with a lower apply order: OneFS refuses order n until
// orders 1 to n-1 exist (500 "Invalid apply order"), and in one apply they are created in no particular order.
var filePoolApplyOrderWait = 60 * time.Second

// filePoolApplyOrderGap tells whether OneFS refused an apply order that would leave a gap.
func filePoolApplyOrderGap(err error) bool {
	return errorSays(err, "Invalid apply order")
}

// filePoolPolicyCall runs one policy change under the lock, retrying while its apply order leaves a gap.
func filePoolPolicyCall(ctx context.Context, call func() error) error {
	return retryWhile(ctx, filePoolApplyOrderWait, filePoolApplyOrderGap, func() error {
		filePoolPolicy.Lock()
		defer filePoolPolicy.Unlock()
		return call()
	})
}

// filePoolPolicyError is the error message of a failed policy change, explaining an apply order gap.
func filePoolPolicyError(err error, errStr string) string {
	message := GetErrorString(err, errStr)
	if filePoolApplyOrderGap(err) {
		message += fmt.Sprintf(". OneFS keeps apply orders contiguous: apply order n needs policies with orders"+
			" 1 to n-1, waited %s for them", filePoolApplyOrderWait)
	}
	return message
}

// CreateFilePoolPolicy Creates a FilePoolPolicy.
func CreateFilePoolPolicy(ctx context.Context, client *client.Client, plan *models.FilePoolPolicyModel) (err error) {
	policyToCreate := powerscale.V12FilepoolPolicy{
		Description: plan.Description.ValueStringPointer(),
		Name:        plan.Name.ValueString(),
	}
	if !plan.ApplyOrder.IsUnknown() {
		policyToCreate.ApplyOrder = plan.ApplyOrder.ValueInt64Pointer()
	}
	actionList, err := buildActionParams(ctx, plan.Actions)
	if err != nil {
		return
	}
	policyToCreate.Actions = append(policyToCreate.Actions, actionList...)

	matchPattern, err := buildFileMatchPattern(ctx, plan)
	if err != nil {
		return
	}
	policyToCreate.FileMatchingPattern = *matchPattern

	if err := filePoolPolicyCall(ctx, func() error {
		_, _, err := client.PscaleOpenAPIClient.FilepoolApi.CreateFilepoolv12FilepoolPolicy(ctx).V12FilepoolPolicy(policyToCreate).Execute()
		return err
	}); err != nil {
		errStr := constants.CreateFilePoolPolicyErrorMsg + "with error: "
		message := filePoolPolicyError(err, errStr)
		return fmt.Errorf("error creating file pool policy: %s", message)
	}
	return
}

// UpdateFilePoolPolicy Updates a FilePoolPolicy parameters.
func UpdateFilePoolPolicy(ctx context.Context, client *client.Client, state *models.FilePoolPolicyModel, plan *models.FilePoolPolicyModel) (err error) {
	policyToUpdate := powerscale.V12FilepoolPolicyExtendedExtended{
		Description: plan.Description.ValueStringPointer(),
		Name:        plan.Name.ValueStringPointer(),
	}
	if !plan.ApplyOrder.IsUnknown() && plan.ApplyOrder.ValueInt64() != state.ApplyOrder.ValueInt64() {
		policyToUpdate.ApplyOrder = plan.ApplyOrder.ValueInt64Pointer()
	}
	actionList, err := buildActionParams(ctx, plan.Actions)
	if err != nil {
		return
	}
	policyToUpdate.Actions = append(policyToUpdate.Actions, actionList...)

	matchPattern, err := buildFileMatchPattern(ctx, plan)
	if err != nil {
		return
	}
	policyToUpdate.FileMatchingPattern = matchPattern
	if err := filePoolPolicyCall(ctx, func() error {
		_, err := client.PscaleOpenAPIClient.FilepoolApi.UpdateFilepoolv12FilepoolPolicy(ctx, state.Name.ValueString()).V12FilepoolPolicy(policyToUpdate).Execute()
		return err
	}); err != nil {
		errStr := constants.UpdateFilePoolPolicyErrorMsg + "with error: "
		message := filePoolPolicyError(err, errStr)
		return fmt.Errorf("error updating file pool policy: %s", message)
	}

	return
}

// DeleteFilePoolPolicy Deletes a FilePoolPolicy.
func DeleteFilePoolPolicy(ctx context.Context, client *client.Client, policyName string) error {
	if err := filePoolPolicyCall(ctx, func() error {
		_, err := client.PscaleOpenAPIClient.FilepoolApi.DeleteFilepoolv12FilepoolPolicy(ctx, policyName).Execute()
		return err
	}); err != nil {
		errStr := constants.DeleteFilePoolPolicyErrorMsg + "with error: "
		message := filePoolPolicyError(err, errStr)
		return fmt.Errorf("error deleting file pool policy - %s : %s", policyName, message)
	}
	return nil
}

// GetFilePoolDefaultPolicy returns default FilePoolPolicy.
func GetFilePoolDefaultPolicy(ctx context.Context, client *client.Client) (defaultPolicy *powerscale.V4FilepoolDefaultPolicyDefaultPolicy, err error) {
	result, _, err := client.PscaleOpenAPIClient.FilepoolApi.GetFilepoolv4FilepoolDefaultPolicy(ctx).Execute()
	if err != nil {
		errStr := constants.ReadFilePoolPolicyErrorMsg + "with error: "
		message := GetErrorString(err, errStr)
		return nil, fmt.Errorf("error getting default file pool policy: %s", message)
	}
	return result.DefaultPolicy, err
}

// UpdateFilePoolDefaultPolicy Updates a default FilePoolPolicy params.
func UpdateFilePoolDefaultPolicy(ctx context.Context, client *client.Client, plan *models.FilePoolPolicyModel) (err error) {
	policyToUpdate := powerscale.V1FilepoolDefaultPolicyExtended{}
	actionList, err := buildActionParams(ctx, plan.Actions)
	if err != nil {
		return
	}
	policyToUpdate.Actions = append(policyToUpdate.Actions, actionList...)
	if _, err := client.PscaleOpenAPIClient.FilepoolApi.UpdateFilepoolv4FilepoolDefaultPolicy(ctx).V4FilepoolDefaultPolicy(policyToUpdate).Execute(); err != nil {
		errStr := constants.UpdateFilePoolPolicyErrorMsg + "with error: "
		message := GetErrorString(err, errStr)
		return fmt.Errorf("error updating default file pool policy: %s", message)
	}
	return
}

// parseActionParams parses action params response to model according different action type.
func parseActionParams(ctx context.Context, actionsResponse []powerscale.V1FilepoolDefaultPolicyAction) (actions []models.V1FilepoolDefaultPolicyAction, err error) {
	actions = make([]models.V1FilepoolDefaultPolicyAction, 0)
	for _, action := range actionsResponse {
		actionModel := models.V1FilepoolDefaultPolicyAction{ActionType: types.StringValue(action.ActionType)}
		correctType := false
		switch action.ActionType {
		case FilePoolPolicyActionSetRequestedProtectionType:
			if value, ok := action.ActionParam.(string); ok {
				correctType = true
				actionModel.RequestedProtectionAction = types.StringValue(value)
			}
		case FilePoolPolicyActionSetDataAccessPatternType:
			if value, ok := action.ActionParam.(string); ok {
				correctType = true
				actionModel.DataAccessPatternAction = types.StringValue(value)
			}
		case FilePoolPolicyActionEnableCoalescerType:
			if value, ok := action.ActionParam.(bool); ok {
				correctType = true
				actionModel.EnableCoalescerAction = types.BoolValue(value)
			}
		case FilePoolPolicyActionEnablePackingType:
			if value, ok := action.ActionParam.(bool); ok {
				correctType = true
				actionModel.EnablePackingAction = types.BoolValue(value)
			}
		case FilePoolPolicyActionApplyDataStoragePolicyType:
			paramBytes, err := json.Marshal(action.ActionParam)
			if err != nil {
				return actions, err
			}
			jsonModel := &models.V12StoragePolicyActionParamsJSONModel{}
			if err = json.Unmarshal(paramBytes, jsonModel); err != nil {
				return actions, err
			}
			correctType = true
			actionModel.DataStoragePolicyAction = &models.V12StoragePolicyActionParams{
				SSDStrategy: types.StringValue(jsonModel.SSDStrategy),
				StoragePool: types.StringValue(jsonModel.StoragePool),
			}
		case FilePoolPolicyActionApplySnapshotStoragePolicyType:
			paramBytes, err := json.Marshal(action.ActionParam)
			if err != nil {
				return actions, err
			}
			jsonModel := &models.V12StoragePolicyActionParamsJSONModel{}
			if err = json.Unmarshal(paramBytes, jsonModel); err != nil {
				return actions, err
			}
			correctType = true
			actionModel.SnapshotStoragePolicyAction = &models.V12StoragePolicyActionParams{
				SSDStrategy: types.StringValue(jsonModel.SSDStrategy),
				StoragePool: types.StringValue(jsonModel.StoragePool),
			}
		case FilePoolPolicyActionSetCloudPoolPolicyType:
			paramBytes, err := json.Marshal(action.ActionParam)
			if err != nil {
				return actions, err
			}
			jsonModel := &models.V12CloudPolicyArchiveParamsJSONModel{}
			if err = json.Unmarshal(paramBytes, jsonModel); err != nil {
				return actions, err
			}
			if jsonModel.CloudPolicyActionParams != nil {
				cloudAction, diags := parseCloudPolicyAction(ctx, jsonModel.CloudPolicyActionParams)
				if diags.HasError() {
					return actions, fmt.Errorf("unexpected cloudpool action param: %v", diags)
				}
				correctType = true
				actionModel.CloudPoolPolicyAction = cloudAction
			}
		default:
			return actions, fmt.Errorf("unexpected action type: %s", action.ActionType)
		}
		if !correctType {

			return actions, fmt.Errorf("unexpected action param: %v for this action type: %s", action.ActionParam, action.ActionType)
		}
		actions = append(actions, actionModel)
	}
	return
}

// buildActionParams builds action params according different action type.
func buildActionParams(ctx context.Context, actions []models.V1FilepoolDefaultPolicyAction) (actionsListBody []powerscale.V1FilepoolDefaultPolicyAction, err error) {
	actionMap := map[string]powerscale.V1FilepoolDefaultPolicyAction{
		FilePoolPolicyActionSetRequestedProtectionType:     {ActionType: FilePoolPolicyActionSetRequestedProtectionType, ActionParam: nil},
		FilePoolPolicyActionSetDataAccessPatternType:       {ActionType: FilePoolPolicyActionSetDataAccessPatternType, ActionParam: nil},
		FilePoolPolicyActionEnableCoalescerType:            {ActionType: FilePoolPolicyActionEnableCoalescerType, ActionParam: nil},
		FilePoolPolicyActionEnablePackingType:              {ActionType: FilePoolPolicyActionEnablePackingType, ActionParam: nil},
		FilePoolPolicyActionApplyDataStoragePolicyType:     {ActionType: FilePoolPolicyActionApplyDataStoragePolicyType, ActionParam: nil},
		FilePoolPolicyActionApplySnapshotStoragePolicyType: {ActionType: FilePoolPolicyActionApplySnapshotStoragePolicyType, ActionParam: nil},
		FilePoolPolicyActionSetCloudPoolPolicyType:         {ActionType: FilePoolPolicyActionSetCloudPoolPolicyType, ActionParam: nil},
	}
	for _, action := range actions {
		switch action.ActionType.ValueString() {
		case FilePoolPolicyActionSetRequestedProtectionType:
			actionBody := actionMap[FilePoolPolicyActionSetRequestedProtectionType]
			if actionBody.ActionParam != nil {
				return actionsListBody, fmt.Errorf("duplicated action type: %s", FilePoolPolicyActionSetRequestedProtectionType)
			}
			actionBody.ActionParam = action.RequestedProtectionAction.ValueString()
			actionMap[FilePoolPolicyActionSetRequestedProtectionType] = actionBody
		case FilePoolPolicyActionSetDataAccessPatternType:
			actionBody := actionMap[FilePoolPolicyActionSetDataAccessPatternType]
			if actionBody.ActionParam != nil {
				return actionsListBody, fmt.Errorf("duplicated action type: %s", FilePoolPolicyActionSetDataAccessPatternType)
			}
			actionBody.ActionParam = action.DataAccessPatternAction.ValueString()
			actionMap[FilePoolPolicyActionSetDataAccessPatternType] = actionBody
		case FilePoolPolicyActionEnableCoalescerType:
			actionBody := actionMap[FilePoolPolicyActionEnableCoalescerType]
			if actionBody.ActionParam != nil {
				return actionsListBody, fmt.Errorf("duplicated action type: %s", FilePoolPolicyActionEnableCoalescerType)
			}
			actionBody.ActionParam = action.EnableCoalescerAction.ValueBool()
			actionMap[FilePoolPolicyActionEnableCoalescerType] = actionBody
		case FilePoolPolicyActionEnablePackingType:
			actionBody := actionMap[FilePoolPolicyActionEnablePackingType]
			if actionBody.ActionParam != nil {
				return actionsListBody, fmt.Errorf("duplicated action type: %s", FilePoolPolicyActionEnablePackingType)
			}
			actionBody.ActionParam = action.EnablePackingAction.ValueBool()
			actionMap[FilePoolPolicyActionEnablePackingType] = actionBody
		case FilePoolPolicyActionApplyDataStoragePolicyType:
			actionBody := actionMap[FilePoolPolicyActionApplyDataStoragePolicyType]
			if actionBody.ActionParam != nil {
				return actionsListBody, fmt.Errorf("duplicated action type: %s", FilePoolPolicyActionApplyDataStoragePolicyType)
			}
			dataStoragePolicyAction := models.V12StoragePolicyActionParamsJSONModel{}
			if err = ReadFromState(ctx, action.DataStoragePolicyAction, &dataStoragePolicyAction); err != nil {
				return
			}
			actionBody.ActionParam = dataStoragePolicyAction
			actionMap[FilePoolPolicyActionApplyDataStoragePolicyType] = actionBody
		case FilePoolPolicyActionApplySnapshotStoragePolicyType:
			actionBody := actionMap[FilePoolPolicyActionApplySnapshotStoragePolicyType]
			if actionBody.ActionParam != nil {
				return actionsListBody, fmt.Errorf("duplicated action type: %s", FilePoolPolicyActionApplySnapshotStoragePolicyType)
			}
			snapshotStoragePolicyAction := models.V12StoragePolicyActionParamsJSONModel{}
			if err = ReadFromState(ctx, action.SnapshotStoragePolicyAction, &snapshotStoragePolicyAction); err != nil {
				return
			}
			actionBody.ActionParam = snapshotStoragePolicyAction
			actionMap[FilePoolPolicyActionApplySnapshotStoragePolicyType] = actionBody
		case FilePoolPolicyActionSetCloudPoolPolicyType:
			actionBody := actionMap[FilePoolPolicyActionSetCloudPoolPolicyType]
			if actionBody.ActionParam != nil {
				return actionsListBody, fmt.Errorf("duplicated action type: %s", FilePoolPolicyActionSetCloudPoolPolicyType)
			}
			if action.CloudPoolPolicyAction == nil {
				return actionsListBody, fmt.Errorf("cloudpool_policy_action is required for action type %s", FilePoolPolicyActionSetCloudPoolPolicyType)
			}
			cloudPoolPolicyAction, diags := buildCloudPolicyAction(ctx, action.CloudPoolPolicyAction)
			if diags.HasError() {
				return actionsListBody, fmt.Errorf("invalid cloudpool_policy_action: %v", diags)
			}
			actionBody.ActionParam = models.V12CloudPolicyArchiveParamsJSONModel{CloudPolicyActionParams: cloudPoolPolicyAction}
			actionMap[FilePoolPolicyActionSetCloudPoolPolicyType] = actionBody
		default:
			return actionsListBody, fmt.Errorf("unexpected action type: %s", action.ActionType.ValueString())
		}
	}
	for _, value := range actionMap {
		actionsListBody = append(actionsListBody, value)
	}
	return
}

// buildFileMatchPattern builds criteria into FileMatchPattern.
func buildFileMatchPattern(ctx context.Context, plan *models.FilePoolPolicyModel) (matchPattern *powerscale.V1FilepoolPolicyFileMatchingPattern, err error) {
	orCriteriaListBody := make([]powerscale.V1FilepoolPolicyFileMatchingPatternOrCriteriaItem, 0)
	for _, orCriteria := range plan.FileMatchingPattern.OrCriteria {
		andCriteriaListBody := make([]powerscale.V1FilepoolPolicyFileMatchingPatternOrCriteriaItemAndCriteriaItem, 0)
		for _, andCriteria := range orCriteria.AndCriteria {
			andCriteriaBody := powerscale.V1FilepoolPolicyFileMatchingPatternOrCriteriaItemAndCriteriaItem{}
			if err = ReadFromState(ctx, andCriteria, &andCriteriaBody); err != nil {
				return nil, err
			}
			switch andCriteria.Type.ValueString() {
			case "name", "custom_attribute", "file_type", "path":
				andCriteriaBody.Value = andCriteria.Value.ValueString()
			case "link_count", "accessed_time", "birth_time", "changed_time", "metadata_changed_time", "size":
				v, err := strconv.ParseInt(andCriteria.Value.ValueString(), 10, 64)
				if err != nil {
					return nil, fmt.Errorf("input value should be an integral string. unexpected value:%s for criteria type: %s", andCriteria.Value.ValueString(), andCriteria.Type.ValueString())
				}
				andCriteriaBody.Value = v
			default:
				return nil, fmt.Errorf("unsupported criteria type: %s", andCriteria.Type.ValueString())
			}
			andCriteriaListBody = append(andCriteriaListBody, andCriteriaBody)
		}
		orCriteriaBody := powerscale.V1FilepoolPolicyFileMatchingPatternOrCriteriaItem{AndCriteria: andCriteriaListBody}
		orCriteriaListBody = append(orCriteriaListBody, orCriteriaBody)
	}
	matchPattern = &powerscale.V1FilepoolPolicyFileMatchingPattern{OrCriteria: orCriteriaListBody}
	return
}

// parseFileMatchPattern parses FileMatchPattern response to terraform model.
func parseFileMatchPattern(ctx context.Context, matchPattern *powerscale.V1FilepoolPolicyFileMatchingPattern) (pattern *models.V1FilepoolPolicyFileMatchingPattern, err error) {
	orCriteriaList := make([]models.V1FilepoolPolicyFileMatchingPatternOrCriteriaItem, 0)
	for _, orCriteria := range matchPattern.OrCriteria {
		andCriteriaList := make([]models.V1FilepoolPolicyFileMatchingPatternOrCriteriaItemAndCriteriaItem, 0)
		for _, andCriteria := range orCriteria.AndCriteria {
			andCriteriaModel := models.V1FilepoolPolicyFileMatchingPatternOrCriteriaItemAndCriteriaItem{}
			if err = CopyFields(ctx, andCriteria, &andCriteriaModel); err != nil {
				return
			}
			correctType := false
			switch andCriteria.Type {
			case "name", "custom_attribute", "file_type", "path":
				if value, ok := andCriteria.Value.(string); ok {
					correctType = true
					andCriteriaModel.Value = types.StringValue(value)
				}
			case "link_count", "accessed_time", "birth_time", "changed_time", "metadata_changed_time", "size":
				if value, ok := andCriteria.Value.(float64); ok {
					correctType = true
					andCriteriaModel.Value = types.StringValue(strconv.FormatInt(int64(value), 10))
				}
			default:
				return nil, fmt.Errorf("unsupported criteria type: %s", andCriteria.Type)
			}
			if !correctType {
				return nil, fmt.Errorf("unexpected value for criteria type: %s", andCriteria.Type)
			}
			andCriteriaList = append(andCriteriaList, andCriteriaModel)
		}
		orCriteriaList = append(orCriteriaList, models.V1FilepoolPolicyFileMatchingPatternOrCriteriaItem{AndCriteria: andCriteriaList})
	}
	return &models.V1FilepoolPolicyFileMatchingPattern{OrCriteria: orCriteriaList}, nil
}

// IsPolicyParamInvalid Verify if policy params is valid for default policy and common policy.
func IsPolicyParamInvalid(plan models.FilePoolPolicyModel) error {
	if plan.IsDefaultPolicy.ValueBool() {
		if plan.Name.ValueString() != FilePoolDefaultPolicyName {
			return fmt.Errorf("the default policy name should be \"Default policy\"")
		}
		if plan.FileMatchingPattern != nil || !plan.ApplyOrder.IsUnknown() || !plan.Description.IsUnknown() {
			return fmt.Errorf("may not specify file_matching_pattern, apply_order and description for default policy")
		}
		if plan.Actions != nil {
			for _, action := range plan.Actions {
				if action.ActionType.ValueString() == FilePoolPolicyActionSetCloudPoolPolicyType {
					return fmt.Errorf("default policy not support \"set_cloudpool_policy\" action")
				}
			}
		}
		return nil
	}

	if plan.FileMatchingPattern == nil {
		return fmt.Errorf("file_matching_pattern is required")
	}
	return nil
}

// cloudPolicyCacheAttrTypes are the attribute types of cloudpool_policy_action.cache.
var cloudPolicyCacheAttrTypes = map[string]attr.Type{
	"expiration": types.Int64Type,
	"read_ahead": types.StringType,
	"type":       types.StringType,
}

// buildCloudPolicyAction builds the set_cloudpool_policy parameters from the plan, sending only the values it knows.
func buildCloudPolicyAction(ctx context.Context, action *models.V12CloudPolicyActionParams) (*models.V12CloudPolicyActionParamsJSONModel, diag.Diagnostics) {
	body := &models.V12CloudPolicyActionParamsJSONModel{
		Pool:                       KnownStringPointer(action.Pool),
		ArchiveSnapshotFiles:       KnownBoolPointer(action.ArchiveSnapshotFiles),
		Compression:                KnownBoolPointer(action.Compression),
		DataRetention:              KnownInt64Pointer(action.DataRetention),
		Encryption:                 KnownBoolPointer(action.Encryption),
		FullBackupRetention:        KnownInt64Pointer(action.FullBackupRetention),
		IncrementalBackupRetention: KnownInt64Pointer(action.IncrementalBackupRetention),
		WritebackFrequency:         KnownInt64Pointer(action.WritebackFrequency),
	}
	if action.Cache.IsNull() || action.Cache.IsUnknown() {
		return body, nil
	}
	var cache models.V12CloudPolicyActionCacheParams
	if diags := action.Cache.As(ctx, &cache, basetypes.ObjectAsOptions{UnhandledUnknownAsEmpty: true}); diags.HasError() {
		return nil, diags
	}
	cacheBody := &models.V12CloudPolicyActionCacheParamsJSONModel{
		Expiration: KnownInt64Pointer(cache.Expiration),
		ReadAhead:  KnownStringPointer(cache.ReadAhead),
		Type:       KnownStringPointer(cache.Type),
	}
	if cacheBody.Expiration != nil || cacheBody.ReadAhead != nil || cacheBody.Type != nil {
		body.Cache = cacheBody
	}
	return body, nil
}

// parseCloudPolicyAction maps the set_cloudpool_policy parameters OneFS returns to the Terraform model.
func parseCloudPolicyAction(ctx context.Context, params *models.V12CloudPolicyActionParamsJSONModel) (*models.V12CloudPolicyActionParams, diag.Diagnostics) {
	action := &models.V12CloudPolicyActionParams{
		Pool:                       types.StringPointerValue(params.Pool),
		ArchiveSnapshotFiles:       types.BoolPointerValue(params.ArchiveSnapshotFiles),
		Compression:                types.BoolPointerValue(params.Compression),
		DataRetention:              types.Int64PointerValue(params.DataRetention),
		Encryption:                 types.BoolPointerValue(params.Encryption),
		FullBackupRetention:        types.Int64PointerValue(params.FullBackupRetention),
		IncrementalBackupRetention: types.Int64PointerValue(params.IncrementalBackupRetention),
		WritebackFrequency:         types.Int64PointerValue(params.WritebackFrequency),
		Cache:                      types.ObjectNull(cloudPolicyCacheAttrTypes),
	}
	if params.Cache == nil {
		return action, nil
	}
	cache, diags := types.ObjectValueFrom(ctx, cloudPolicyCacheAttrTypes, models.V12CloudPolicyActionCacheParams{
		Expiration: types.Int64PointerValue(params.Cache.Expiration),
		ReadAhead:  types.StringPointerValue(params.Cache.ReadAhead),
		Type:       types.StringPointerValue(params.Cache.Type),
	})
	action.Cache = cache
	return action, diags
}

// alignActions orders the actions OneFS returns like the prior ones (OneFS keeps its own order). With a prior
// list, only the action types it manages are kept: the default policy always holds every action type, and a
// configuration may manage only some of them. Without one (import), every action OneFS returns is kept.
func alignActions(read, prior []models.V1FilepoolDefaultPolicyAction) []models.V1FilepoolDefaultPolicyAction {
	if prior == nil && len(read) == 0 {
		return nil
	}
	if prior == nil {
		return read
	}
	byType := make(map[string]models.V1FilepoolDefaultPolicyAction, len(read))
	for _, a := range read {
		byType[a.ActionType.ValueString()] = a
	}
	out := make([]models.V1FilepoolDefaultPolicyAction, 0, len(read))
	for _, p := range prior {
		if a, ok := byType[p.ActionType.ValueString()]; ok {
			out = append(out, a)
			delete(byType, p.ActionType.ValueString())
		}
	}
	return out
}

// alignFileMatchPattern keeps the criteria OneFS returns in the shape and order the prior model wrote them: OneFS
// reorders criteria (and groups of criteria), stores a path relative to /ifs ("/ifs/data" comes back as "data")
// and fills in case_sensitive, begins_with and the other flags. A flag the prior model leaves out stays null while
// OneFS holds its default (false or empty). Criteria are matched on their content, not their position.
func alignFileMatchPattern(read, prior *models.V1FilepoolPolicyFileMatchingPattern) *models.V1FilepoolPolicyFileMatchingPattern {
	if read == nil {
		return nil
	}
	var priorGroups []models.V1FilepoolPolicyFileMatchingPatternOrCriteriaItem
	if prior != nil {
		priorGroups = prior.OrCriteria
	}
	used := make([]bool, len(read.OrCriteria))
	groups := make([]models.V1FilepoolPolicyFileMatchingPatternOrCriteriaItem, 0, len(read.OrCriteria))
	for _, pg := range priorGroups {
		for i, rg := range read.OrCriteria {
			if !used[i] && sameCriteria(rg.AndCriteria, pg.AndCriteria) {
				used[i] = true
				groups = append(groups, models.V1FilepoolPolicyFileMatchingPatternOrCriteriaItem{AndCriteria: alignAndCriteria(rg.AndCriteria, pg.AndCriteria)})
				break
			}
		}
	}
	for i, rg := range read.OrCriteria {
		if !used[i] {
			groups = append(groups, models.V1FilepoolPolicyFileMatchingPatternOrCriteriaItem{AndCriteria: alignAndCriteria(rg.AndCriteria, nil)})
		}
	}
	return &models.V1FilepoolPolicyFileMatchingPattern{OrCriteria: groups}
}

// criterionMatches reports whether a criterion OneFS returns is the one the prior model wrote: same type and value
// (a path compared relative to /ifs), and the same field, operator and units where the prior model sets them.
func criterionMatches(read, prior models.V1FilepoolPolicyFileMatchingPatternOrCriteriaItemAndCriteriaItem) bool {
	if read.Type.ValueString() != prior.Type.ValueString() {
		return false
	}
	rv, pv := read.Value.ValueString(), prior.Value.ValueString()
	if read.Type.ValueString() == "path" {
		rv, pv = ifsRelative(rv), ifsRelative(pv)
	}
	if rv != pv {
		return false
	}
	for _, f := range [][2]types.String{{read.Field, prior.Field}, {read.Operator, prior.Operator}, {read.Units, prior.Units}} {
		if !f[1].IsNull() && f[0].ValueString() != f[1].ValueString() {
			return false
		}
	}
	return true
}

// sameCriteria reports whether a group OneFS returns holds the criteria of a prior group, in any order.
func sameCriteria(read, prior []models.V1FilepoolPolicyFileMatchingPatternOrCriteriaItemAndCriteriaItem) bool {
	if len(read) != len(prior) {
		return false
	}
	used := make([]bool, len(read))
	for _, p := range prior {
		found := false
		for i, r := range read {
			if !used[i] && criterionMatches(r, p) {
				used[i], found = true, true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// alignAndCriteria orders the criteria OneFS returns like the prior ones and keeps each in its prior shape.
func alignAndCriteria(read, prior []models.V1FilepoolPolicyFileMatchingPatternOrCriteriaItemAndCriteriaItem) []models.V1FilepoolPolicyFileMatchingPatternOrCriteriaItemAndCriteriaItem {
	used := make([]bool, len(read))
	out := make([]models.V1FilepoolPolicyFileMatchingPatternOrCriteriaItemAndCriteriaItem, 0, len(read))
	for j := range prior {
		for i := range read {
			if !used[i] && criterionMatches(read[i], prior[j]) {
				used[i] = true
				c := read[i]
				alignCriterion(&c, &prior[j])
				out = append(out, c)
				break
			}
		}
	}
	for i := range read {
		if !used[i] {
			c := read[i]
			alignCriterion(&c, nil)
			out = append(out, c)
		}
	}
	return out
}

func alignCriterion(c, prior *models.V1FilepoolPolicyFileMatchingPatternOrCriteriaItemAndCriteriaItem) {
	if c.Type.ValueString() == "path" && !c.Value.IsNull() {
		value := c.Value.ValueString()
		switch {
		case prior != nil && !prior.Value.IsNull() && ifsRelative(prior.Value.ValueString()) == ifsRelative(value):
			c.Value = prior.Value
		case !strings.HasPrefix(value, "/"):
			c.Value = types.StringValue("/ifs/" + value)
		}
	}
	if prior != nil {
		// a flag the configuration leaves out is not managed: OneFS fills in its own default per criterion type
		for _, f := range []struct{ v, p *types.Bool }{{&c.AttributeExists, &prior.AttributeExists},
			{&c.BeginsWith, &prior.BeginsWith}, {&c.CaseSensitive, &prior.CaseSensitive}, {&c.UseRelativeTime, &prior.UseRelativeTime}} {
			if f.p.IsNull() {
				*f.v = types.BoolNull()
			}
		}
		for _, f := range []struct{ v, p *types.String }{{&c.Field, &prior.Field}, {&c.Operator, &prior.Operator}, {&c.Units, &prior.Units}} {
			if f.p.IsNull() {
				*f.v = types.StringNull()
			}
		}
		return
	}
	// import: only the defaults OneFS fills in (false, empty) are left out
	for _, v := range []*types.Bool{&c.AttributeExists, &c.BeginsWith, &c.CaseSensitive, &c.UseRelativeTime} {
		if !v.IsNull() && !v.ValueBool() {
			*v = types.BoolNull()
		}
	}
	for _, v := range []*types.String{&c.Field, &c.Operator, &c.Units} {
		if !v.IsNull() && v.ValueString() == "" {
			*v = types.StringNull()
		}
	}
}

// ifsRelative returns a file pool path the way OneFS stores it, relative to /ifs.
func ifsRelative(path string) string {
	return strings.TrimPrefix(strings.TrimPrefix(path, "/ifs"), "/")
}
