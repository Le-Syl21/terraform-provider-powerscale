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

# Available actions: Create and  Update updates the syncIQ  global settings. Delete will delete the state file. Import action is also available.
# After `terraform apply` of this example file will update the settings according to the attributes set in the config

# PowerScale SynIQ global settings allows you to manage the global settings on the Powerscale array
resource "powerscale_synciq_global_settings" "example" {
  preferred_rpo_alert = 3
  source_network = {
    subnet = "subnet0"
    pool   = "pool0"
  }
  report_email            = ["example1@mail.com", "example2@mail.com"]
  renegotiation_period    = 28800
  service                 = "paused"
  rpo_alerts              = true
  restrict_target_network = true
  report_max_count        = 2000
}

# On a target cluster: require a password (pre-shared key) from the source policies replicating to it.
# Each source policy then sends the same value with its own password_wo. Encryption is the preferred
# protection; use the password only where SyncIQ encryption cannot be set up.
variable "synciq_target_password" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "powerscale_synciq_global_settings" "target" {
  # Write-only (Terraform 1.11 or later): sent whenever password_wo_version changes, never stored in
  # the plan or state. A new password_wo_version without password_wo removes the password.
  password_wo         = var.synciq_target_password
  password_wo_version = 1
}

# There are other attributes as well. Please refer the documentation.
# After the execution of above resource block, settings would have been updated on the PowerScale array. For more information, Please check the terraform state file.