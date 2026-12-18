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
# The cluster-wide CloudPools defaults: what a cloudpool_policy_action takes for the parameters it leaves out.
# A singleton: destroy only removes it from the state, the settings stay as they are.

resource "powerscale_cloud_settings" "example" {
  default_compression_enabled = true
  default_writeback_frequency = 32400 # seconds
  default_cache_expiration    = 86400 # seconds
  default_cache_read_ahead    = "partial"
}
