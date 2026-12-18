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
# A CloudPools account: where and how a cloud pool archives files. Here the S3 service of another PowerScale
# cluster (type "ecs"). The key is write-only (Terraform 1.11 or later): it is never stored in the plan or state,
# and is sent again whenever key_wo_version changes.

variable "cloud_access_id" {
  type = string
}

variable "cloud_secret_key" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "powerscale_cloud_account" "example" {
  # Required
  name             = "target-cluster"
  type             = "ecs"
  uri              = "https://target-cluster.example.com:9021"
  account_username = var.cloud_access_id

  # Needed to create the account; increment key_wo_version to send a new key
  key_wo         = var.cloud_secret_key
  key_wo_version = 1

  # Optional
  skip_ssl_validation = false
  enabled             = true

  # Destroying the account makes the files archived through it impossible to recall:
  # set this to true and apply before a destroy
  acknowledge_force_delete = false
}
