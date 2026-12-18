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

# Available actions: Create, Update (name, expires), Delete and Import
# After `terraform apply` of this example file it will create a new snapshot for the path name set in `path` attribute on the PowerScale

# Note: This resource takes a single snapshot at a point in time, for example a reference to keep before a change or
# the source of a writable snapshot or of a restore. To take snapshots on a regular cadence, use the
# powerscale_snapshot_schedule resource: the snapshots it takes are not managed by Terraform.

# PowerScale Snapshots is a logical pointer to data that is stored on a cluster at a specific point in time.
resource "powerscale_snapshot" "snap" {

  # Required path to the filesystem to which the snapshot will be taken of
  # This cannot be changed after create
  path = "/ifs/tfacc_file_system_test"

  # Optional name of the new snapshot. If unset uses the current date and time for the name attribute (Can be modified)
  name = "tfacc_snapshot_1"

  # Optional set_expires: the amount of time from creation before the snapshot expires and becomes eligible for
  # automatic deletion. Options: Never (default if unset), 1 Day, 1 Week, 1 Month.
  # Write-only (Terraform 1.11 or later): only used at creation, never stored in the state; changing it later does nothing.
  set_expires = "1 Day"

  # Optional expires: the expiry as a Unix Epoch time (0 = never expires). Set it to move the expiry of an existing
  # snapshot; left out, the expiry the snapshot has is kept. At creation it takes precedence over set_expires.
  # expires = 1767225600
}

# After the execution of above resource block, snapshot would have been created on the PowerScale array. For more information, Please check the terraform state file. 