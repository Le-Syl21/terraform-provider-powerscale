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

# Available actions: Create, Update, Delete and Import.
# A CloudPools pool: the target of the cloudpool_policy_action of a powerscale_filepool_policy.

resource "powerscale_cloud_pool" "example" {
  # Required
  name     = "archive"
  type     = "ecs"
  accounts = [powerscale_cloud_account.example.name]

  # Optional
  description = "Cold data of /ifs/projects"

  # Destroying the pool may make the files archived through it impossible to recall:
  # set this to true and apply before a destroy
  acknowledge_force_delete = false
}

# Archive the files under /ifs/projects/archive. OneFS keeps the apply orders of the policies contiguous:
# a policy with apply_order 2 needs the one with order 1 to exist first (depends_on). The archive runs with the
# SmartPools job, or at once for given files with `isi cloud archive`.
resource "powerscale_filepool_policy" "archive" {
  name        = "archive-projects"
  apply_order = 1
  file_matching_pattern = {
    or_criteria = [
      {
        and_criteria = [
          {
            type     = "path"
            operator = "=="
            value    = "/ifs/projects/archive"
          }
        ]
      }
    ]
  }
  actions = [
    {
      action_type = "set_cloudpool_policy"
      cloudpool_policy_action = {
        pool        = powerscale_cloud_pool.example.name
        compression = true
      }
    }
  ]
}
