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
# A certificate authority trusted by the cluster, here the one that issued the SyncIQ server certificate of the
# peer cluster. The file must be on the cluster file system first (see powerscale_synciq_server_certificate).
resource "powerscale_certificate_authority" "peer_ca" {
  # Required to install the authority; a new path replaces the resource.
  path = "/ifs/data/certs/target-cluster-ca.pem"

  # Can be changed in place.
  name        = "target-cluster-ca"
  description = "Issuer of the SyncIQ certificate of the target cluster"
}
