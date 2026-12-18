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

# Restore snapshot using snaprevert job. The revert needs a SnapRevert domain on the snapshot path: the resource
# creates it when missing (the SyncIQ service must be on), and terraform destroy removes only a domain it created.
# Before reverting, OneFS takes a snapshot of the current data, <snapshot name>.pre_revert.<epoch>, the way back if
# the revert was a mistake: Terraform never deletes it. Left alone it never expires; pre_revert_expires gives it a
# retention instead. Its name is in pre_revert_snapshot.
resource "powerscale_snapshot_restore" "test" {
  snaprevert_params = {
    allow_dup          = true
    snapshot_id        = "snapshot_id"
    pre_revert_expires = "1 Month" # Options: Never, 1 Day, 1 Week, 1 Month; changing it does not revert again
  }
}

# Restore snapshot using copy operation
resource "powerscale_snapshot_restore" "test" {
  copy_params = {
    directory = {
      source      = "Path of the snapshot to copy" # e.g. /namespace/ifs/.snapshot/snapshot_name/directory
      destination = "Path of the destination"      # '/' is not required at the start e.g. ifs/dest
      overwrite   = true
    }
  }
}

# Restore snapshot using clone operation
resource "powerscale_snapshot_restore" "test" {
  clone_params = {
    source      = "Path of the file to clone" # its live path, e.g. /namespace/ifs/directory/file: OneFS reads it from the snapshot
    destination = "Path of the destination"   # '/' is not required at the start e.g. ifs/dest/test.txt
    snapshot_id = "Snapshot ID"
  }
}
