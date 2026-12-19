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

# Available actions: invoke. Resets a SyncIQ policy (isi sync policies reset): OneFS drops its
# incremental state and its source snapshot, and the next run is a full or differential replication.
# Terraform 1.14 or later. Configure the provider on the SOURCE cluster.
# Dell recommends it only for an error that cannot be fixed otherwise, and after a broken target association.

action "powerscale_synciq_policy_reset" "example" {
  config {
    # Name or ID of the policy
    policy = "policy1"
  }
}

# Run it on demand:
#   terraform apply -invoke=action.powerscale_synciq_policy_reset.example
