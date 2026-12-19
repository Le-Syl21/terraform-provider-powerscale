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

# Available actions: invoke. Breaks the association between a SyncIQ policy and this cluster, its target
# (isi sync target break). Terraform 1.14 or later. Configure the provider on the TARGET cluster.
# Dell recommends it only when the source cluster is gone for good. The source policy then refuses
# to run until it is reset (powerscale_synciq_policy_reset, on the source cluster).

# The associations this cluster holds, with their failover state.
data "powerscale_synciq_target_policy" "all" {}

action "powerscale_synciq_target_break" "example" {
  config {
    # Name or ID of the policy, as listed by the powerscale_synciq_target_policy data source
    policy = "policy1"
    # Optional: ignore any running job of the policy (default false)
    force = false
  }
}

# Run it on demand:
#   terraform apply -invoke=action.powerscale_synciq_target_break.example
# or tie it to a resource with a lifecycle action_trigger.
