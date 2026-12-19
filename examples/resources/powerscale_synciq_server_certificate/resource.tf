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
# The certificate this cluster presents to its SyncIQ peers. OneFS requires encrypted SyncIQ by default
# (encryption_required in powerscale_synciq_global_settings): each cluster needs its own server certificate,
# the peer's certificate (powerscale_synciq_peer_certificate) and the authority that issued it
# (powerscale_certificate_authority).
# The files must be on the cluster file system first. OneFS keeps its own copy: they can be removed afterwards.
resource "terraform_data" "server_cert" {
  provisioner "file" {
    source      = "/root/certs/source-cluster.pem" # certificate of this cluster
    destination = "/ifs/data/certs/source-cluster.pem"
  }
  provisioner "file" {
    source      = "/root/certs/source-cluster.key" # its private key
    destination = "/ifs/data/certs/source-cluster.key"
  }

  connection {
    type     = "ssh"
    user     = var.username
    password = var.password
    host     = var.powerscaleIP
    port     = var.PowerscaleSSHPort
  }
}

resource "powerscale_synciq_server_certificate" "this_cluster" {
  depends_on = [terraform_data.server_cert]

  # Required to install the certificate; a new path replaces the resource (certificate rotation).
  path     = "/ifs/data/certs/source-cluster.pem"
  key_path = "/ifs/data/certs/source-cluster.key"
  # Only when the key file is encrypted. Write-only (Terraform 1.11 or later): never stored in the state.
  # key_password_wo = var.key_password

  # Can be changed in place.
  name        = "source-cluster"
  description = "SyncIQ identity of the source cluster"
}

# Select it as the SyncIQ certificate of the cluster.
resource "powerscale_synciq_global_settings" "settings" {
  service                = "on"
  encryption_required    = true
  cluster_certificate_id = powerscale_synciq_server_certificate.this_cluster.id
}
