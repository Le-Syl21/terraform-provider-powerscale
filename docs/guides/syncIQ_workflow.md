---
# Copyright (c) 2024-2026 Dell Inc., or its subsidiaries. All Rights Reserved.

# Licensed under the Mozilla Public License Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at

#     http://mozilla.org/MPL/2.0/


# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
page_title: "SyncIQ Workflow",
title: "SyncIQ Workflow"
linkTitle: "SyncIQ Workflow"
---

# SyncIQ Workflow

SyncIQ replicates a directory of a source cluster to a target cluster. This guide sets up an encrypted replication
between two clusters with one Terraform configuration, runs it, reads its report, and shows how to break and reset
the replication when the source cluster is lost.

The same configuration manages both clusters through two provider blocks:

```terraform
provider "powerscale" {
  endpoint = "https://source.example.com:8080"
  username = var.source_username
  password = var.source_password
}

provider "powerscale" {
  alias    = "target"
  endpoint = "https://target.example.com:8080"
  username = var.target_username
  password = var.target_password
}
```

## Step 1: Certificates

By default, OneFS requires SyncIQ to encrypt its traffic with TLS (`encryption_required = true`). Each cluster needs:

- its own server certificate, used for SyncIQ (`powerscale_synciq_server_certificate`);
- the certificate authority that signed the server certificate of the other cluster (`powerscale_certificate_authority`);
- the server certificate of the other cluster, as a peer certificate (`powerscale_synciq_peer_certificate`).

The certificate and key files must already be on the cluster, under `/ifs`.

```terraform
resource "powerscale_synciq_server_certificate" "source" {
  path     = "/ifs/certs/source.pem"
  key_path = "/ifs/certs/source.key"
  name     = "synciq-source"
}

resource "powerscale_certificate_authority" "source" {
  path = "/ifs/certs/ca.pem"
  name = "synciq-ca"
}

resource "powerscale_synciq_peer_certificate" "source" {
  path       = "/ifs/certs/target.pem"
  name       = "synciq-target"
  depends_on = [powerscale_certificate_authority.source]
}

resource "powerscale_synciq_server_certificate" "target" {
  provider = powerscale.target
  path     = "/ifs/certs/target.pem"
  key_path = "/ifs/certs/target.key"
  name     = "synciq-target"
}

resource "powerscale_certificate_authority" "target" {
  provider = powerscale.target
  path     = "/ifs/certs/ca.pem"
  name     = "synciq-ca"
}

resource "powerscale_synciq_peer_certificate" "target" {
  provider   = powerscale.target
  path       = "/ifs/certs/source.pem"
  name       = "synciq-source"
  depends_on = [powerscale_certificate_authority.target]
}
```

## Step 2: Enable the SyncIQ service

`powerscale_synciq_global_settings` enables the service and selects the server certificate on each cluster.
On the target, `password_wo` optionally sets the SyncIQ pre-shared key: the target then refuses any policy that does
not send the same password. The password is write-only (Terraform 1.11 and later): change `password_wo_version` to
send it again, or set a new version without `password_wo` to remove it.

```terraform
variable "synciq_password" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "powerscale_synciq_global_settings" "source" {
  service                = "on"
  encryption_required    = true
  cluster_certificate_id = powerscale_synciq_server_certificate.source.id
}

resource "powerscale_synciq_global_settings" "target" {
  provider               = powerscale.target
  service                = "on"
  encryption_required    = true
  cluster_certificate_id = powerscale_synciq_server_certificate.target.id
  password_wo            = var.synciq_password
  password_wo_version    = 1
}
```

## Step 3: Create the policy

The policy lives on the source cluster. `target_certificate_id` is the peer certificate of the target, and
`password_wo` must match the password of the target, if any.

`schedule` chooses how the policy runs:

- `when-source-modified` replicates continuously, a short while (`job_delay`) after each change of the source;
- `when-snapshot-taken` replicates each snapshot of the source directory, for example to keep a copy of the
  snapshots on another cluster;
- a schedule such as `every day at 22:00` runs at fixed times;
- an empty schedule runs only on demand (Step 4).

`source_network` restricts the replication workers to a network pool of the source cluster. Use it when some nodes
of the source cluster cannot reach the target.

```terraform
resource "powerscale_synciq_policy" "policy1" {
  name                  = "policy1"
  action                = "sync" # sync or copy
  source_root_path      = "/ifs/data/source"
  target_host           = "target.example.com"
  target_path           = "/ifs/data/policy1"
  schedule              = ""
  target_certificate_id = powerscale_synciq_peer_certificate.source.id
  password_wo           = var.synciq_password
  password_wo_version   = 1

  source_network = {
    subnet = "subnet0"
    pool   = "pool0"
  }

  depends_on = [
    powerscale_synciq_global_settings.source,
    powerscale_synciq_global_settings.target,
    powerscale_synciq_peer_certificate.target,
  ]
}
```

## Step 4: Run the policy

`powerscale_synciq_replication_job` starts a run of the policy. The other actions of this resource (`resync_prep`,
`allow_write`, `allow_write_revert`) drive a failover and a failback, as described in the Dell SyncIQ documentation.

```terraform
resource "powerscale_synciq_replication_job" "job1" {
  id        = powerscale_synciq_policy.policy1.name
  action    = "run"
  is_paused = false
}
```

## Step 5: Read the reports

Each run leaves a report on the source cluster. On the target cluster, `powerscale_synciq_target_policy` lists the
policies that replicate to it.

```terraform
data "powerscale_synciq_replication_report" "policy1" {
  filter {
    policy_name = "policy1"
  }
}

data "powerscale_synciq_target_policy" "all" {
  provider = powerscale.target
}
```

## Step 6: Break and reset the replication

When the source cluster is lost for good, the target directory can be made writable by breaking the association
on the target cluster. The policy then refuses to run until it is reset on the source cluster, and its next run is a
full replication. These are one-off operations, so they are Terraform actions (Terraform 1.14 and later), run on
demand with `terraform apply -invoke=action.<type>.<name>`.

```terraform
action "powerscale_synciq_target_break" "policy1" {
  provider = powerscale.target
  config {
    policy = "policy1"
  }
}

action "powerscale_synciq_policy_reset" "policy1" {
  config {
    policy = "policy1"
  }
}
```

```shell
terraform apply -invoke=action.powerscale_synciq_target_break.policy1
terraform apply -invoke=action.powerscale_synciq_policy_reset.policy1
```

Dell recommends a failover (`allow_write`) rather than a break whenever the source cluster is still available.
