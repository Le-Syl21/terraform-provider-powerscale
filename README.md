<!--
Copyright (c) 2023-2026 Dell Inc., or its subsidiaries. All Rights Reserved.

Licensed under the Mozilla Public License Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://mozilla.org/MPL/2.0/


Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
-->

# Terraform Provider for Dell Technologies PowerScale
[![Contributor Covenant](https://img.shields.io/badge/Contributor%20Covenant-v2.0%20adopted-ff69b4.svg)](https://github.com/dell/terraform-provider-powerscale/blob/main/about/CODE_OF_CONDUCT.md)
[![License](https://img.shields.io/badge/License-MPL_2.0-blue.svg)](https://github.com/dell/terraform-provider-powerscale/blob/main/LICENSE)

The Terraform Provider for Dell Technologies (Dell) PowerScale allows Data Center and IT administrators to use Hashicorp Terraform to automate and orchestrate the provisioning and management of Dell PowerScale storage systems.

The Terraform Provider can be used to manage access zone, active directory, cluster, user, user group, file system, smb share, nfs export, snapshot, snapshot schedule, quota, groupnet, subnet, network pool, network settings, smart pool settings, ldap providers, network rule, file pool policy, ntp server, ntp settings, cluster email settings, acl settings, nfs export settings, role, user mapping rules, role privilege, s3 bucket, nfs global settings, nfs zone settings, smb share settings, smb server settings, namespace acl, cluster identity, cluster snmp, cluster owner, cluster time, support assist, s3 keys, s3 zone settings, s3 global settings, synciq policies, synciq rules, synciq global settings, synciq peer certificates, synciq server certificates, certificate authorities, synciq target policies, writeable snapshots, snapshot restore, nfs alias, synciq replication job, synciq rules, storage pool tiers, cloud accounts, cloud pools and cloud settings. It also provides actions to break a SyncIQ target association and to reset a SyncIQ policy.

The logged-in user configured in the Terraform provider must possess adequate permissions against the target Dell PowerScale System.

## Table of Contents

* [Code of Conduct](https://github.com/dell/dell-terraform-providers/blob/main/docs/CODE_OF_CONDUCT.md)
* [Maintainer Guide](https://github.com/dell/dell-terraform-providers/blob/main/docs/MAINTAINER_GUIDE.md)
* [Committer Guide](https://github.com/dell/dell-terraform-providers/blob/main/docs/COMMITTER_GUIDE.md)
* [Contributing Guide](https://github.com/dell/dell-terraform-providers/blob/main/docs/CONTRIBUTING.md)
* [List of Adopters](https://github.com/dell/dell-terraform-providers/blob/main/docs/ADOPTERS.md)
* [Security](https://github.com/dell/dell-terraform-providers/blob/main/docs/SECURITY.md)
* [Support](#support)
* [License](#license)
* [Prerequisites](#prerequisites)
* [List of DataSources in Terraform Provider for Dell PowerScale](#list-of-datasources-in-terraform-provider-for-dell-powerscale)
* [List of Resources in Terraform Provider for Dell PowerScale](#list-of-resources-in-terraform-provider-for-dell-powerscale)
* [List of Actions in Terraform Provider for Dell PowerScale](#list-of-actions-in-terraform-provider-for-dell-powerscale)
* [Guides](#guides)
* [Releasing, Maintenance and Deprecation](#releasing-maintenance-and-deprecation)
* [Documentation](#documentation)
* [New to Terraform?](#new-to-terraform)

## Support
For any Terraform Provider for Dell PowerScale issues, questions or feedback, please follow our [support process](https://github.com/dell/dell-terraform-providers/blob/main/docs/SUPPORT.md). You can interact with us on [GitHub](https://github.com/dell/dell-terraform-providers) by creating various types of [GitHub Issues](https://github.com/dell/dell-terraform-providers/issues/new/choose) such as bugs, feature requests, and questions.

## License
The Terraform Provider for Dell PowerScale is released and licensed under the MPL-2.0 license. See [LICENSE](LICENSE) for the full terms.

## Prerequisites

| **Terraform Provider** | **PowerScale Version** | **OS**                    | **Terraform**               | **Golang** |
|------------------------|:-----------------------|:--------------------------|-----------------------------|------------|
| v1.8.4                 |  9.16 <br> 9.15 <br> 9.14 | ubuntu22.04 <br>  rhel9.x |    1.13.x <br> 1.14.x <br> 1.15.x | 1.26       |

Write-only arguments, such as `password_wo`, require Terraform 1.11 or later. Actions require Terraform 1.14 or later.

## List of DataSources in Terraform Provider for Dell PowerScale

### Cluster and System Settings

* [Cluster](docs/data-sources/cluster.md)
* [Cluster Email Settings](docs/data-sources/cluster_email.md)
* [NTP Server](docs/data-sources/ntpserver.md)
* [NTP Settings](docs/data-sources/ntpsettings.md)

### Storage and Filesystem Management

* [File System](docs/data-sources/filesystem.md)
* [Quota](docs/data-sources/quota.md)
* [Snapshot](docs/data-sources/snapshot.md)
* [Snapshot Schedule](docs/data-sources/snapshot_schedule.md)
* [Writeable Snapshot](docs/data-sources/writable_snapshot.md)
* [S3 Bucket](docs/data-sources/s3_bucket.md)

### Networking and Access

* [Access Zone](docs/data-sources/accesszone.md)
* [Groupnet](docs/data-sources/groupnet.md)
* [Network Rule](docs/data-sources/network_rule.md)
* [Network Settings](docs/data-sources/network_settings.md)
* [Network Pool](docs/data-sources/networkpool.md)
* [Subnet](docs/data-sources/subnet.md)

### File Sharing

* [NFS Alias](docs/data-sources/nfs_alias.md)
* [NFS Export](docs/data-sources/nfs_export.md)
* [NFS Export Settings](docs/data-sources/nfs_export_settings.md)
* [NFS Global Settings](docs/data-sources/nfs_global_settings.md)
* [NFS Zone Settings](docs/data-sources/nfs_zone_settings.md)
* [SMB Server Settings](docs/data-sources/smb_server_settings.md)
* [SMB Share](docs/data-sources/smb_share.md)
* [SMB Share Settings](docs/data-sources/smb_share_settings.md)

### Data Protection and Replication

* [SyncIQ Policy](docs/data-sources/synciq_policy.md)
* [SyncIQ Global Settings](docs/data-sources/synciq_global_settings.md)
* [SyncIQ Rule](docs/data-sources/synciq_rule.md)
* [SyncIQ Peer Certificate](docs/data-sources/synciq_peer_certificate.md)
* [SyncIQ Replication Report](docs/data-sources/synciq_replication_report.md)
* [SyncIQ Replication Job](docs/data-sources/synciq_replication_job.md)
* [SyncIQ Server Certificate](docs/data-sources/synciq_server_certificate.md)
* [SyncIQ Target Policy](docs/data-sources/synciq_target_policy.md)
* [Certificate Authority](docs/data-sources/certificate_authority.md)

### User and Role Management

* [User](docs/data-sources/user.md)
* [User Group](docs/data-sources/user_group.md)
* [User Mapping Rules](docs/data-sources/user_mapping_rules.md)
* [Role](docs/data-sources/role.md)
* [Role Privilege](docs/data-sources/roleprivilege.md)

### Authentication and Directory Services

* [Active Directory Service Provider](docs/data-sources/adsprovider.md)
* [LDAP Provider](docs/data-sources/ldap_provider.md)

### File Pool and Storage Tiering

* [File Pool Policy](docs/data-sources/filepool_policy.md)
* [Smart Pool Settings](docs/data-sources/smartpool_settings.md)
* [Storage Pool Tier](docs/data-sources/storagepool_tier.md)
* [Cloud Account](docs/data-sources/cloud_account.md)
* [Cloud Pool](docs/data-sources/cloud_pool.md)
* [Cloud Settings](docs/data-sources/cloud_settings.md)

### Namespace and ACL Management

* [Namespace ACL](docs/data-sources/namespace_acl.md)
* [ACL Settings](docs/data-sources/aclsettings.md)

## List of Resources in Terraform Provider for Dell PowerScale

###  Cluster and System Settings

* [Cluster Email Settings](docs/resources/cluster_email.md)
* [Cluster Identity](docs/resources/cluster_identity.md)
* [Cluster SNMP](docs/resources/cluster_snmp.md)
* [Cluster Owner](docs/resources/cluster_owner.md)
* [Cluster Time](docs/resources/cluster_time.md)
* [Support Assist](docs/resources/support_assist.md)

### Storage and Filesystem Management

* [File System](docs/resources/filesystem.md)
* [Quota](docs/resources/quota.md)
* [Snapshot](docs/resources/snapshot.md)
* [Snapshot Restore](docs/resources/snapshot_restore.md)
* [Snapshot Schedule](docs/resources/snapshot_schedule.md)
* [Writeable Snapshot](docs/resources/writable_snapshot.md)
* [S3 Bucket](docs/resources/s3_bucket.md)

### Networking and Access

* [Access Zone](docs/resources/accesszone.md)
* [Groupnet](docs/resources/groupnet.md)
* [Network Rule](docs/resources/network_rule.md)
* [Network Settings](docs/resources/network_settings.md)
* [Network Pool](docs/resources/networkpool.md)
* [Subnet](docs/resources/subnet.md)
* [NTP Server](docs/resources/ntpserver.md)
* [NTP Settings](docs/resources/ntpsettings.md)
* [S3 Global Settings](docs/resources/s3_global_settings.md)
* [S3 Key](docs/resources/s3_key.md)
* [S3 Zone Settings](docs/resources/s3_zone_settings.md)

### File Sharing

* [NFS Alias](docs/resources/nfs_alias.md)
* [NFS Export](docs/resources/nfs_export.md)
* [NFS Export Settings](docs/resources/nfs_export_settings.md)
* [NFS Global Settings](docs/resources/nfs_global_settings.md)
* [NFS Zone Settings](docs/resources/nfs_zone_settings.md)
* [SMB Server Settings](docs/resources/smb_server_settings.md)
* [SMB Share](docs/resources/smb_share.md)
* [SMB Share Settings](docs/resources/smb_share_settings.md)

###  Data Protection and Replication

* [SyncIQ Global Settings](docs/resources/synciq_global_settings.md)
* [SyncIQ Peer Certificate](docs/resources/synciq_peer_certificate.md)
* [SyncIQ Policy](docs/resources/synciq_policy.md)
* [SyncIQ Replication Job](docs/resources/synciq_replication_job.md)
* [SyncIQ Rules](docs/resources/synciq_rules.md)
* [SyncIQ Server Certificate](docs/resources/synciq_server_certificate.md)
* [Certificate Authority](docs/resources/certificate_authority.md)

### User and Role Management

* [User](docs/resources/user.md)
* [User Group](docs/resources/user_group.md)
* [User Mapping Rules](docs/resources/user_mapping_rules.md)
* [Role](docs/resources/role.md)

### Authentication and Directory Services

* [Active Directory Service Provider](docs/resources/adsprovider.md)
* [LDAP Provider](docs/resources/ldap_provider.md)

### File Pool and Storage Tiering

* [File Pool Policy](docs/resources/filepool_policy.md)
* [Smart Pool Settings](docs/resources/smartpool_settings.md)
* [Storage Pool Tier](docs/resources/storagepool_tier.md)
* [Cloud Account](docs/resources/cloud_account.md)
* [Cloud Pool](docs/resources/cloud_pool.md)
* [Cloud Settings](docs/resources/cloud_settings.md)

### Namespace and ACL Management

* [Namespace ACL](docs/resources/namespace_acl.md)
* [ACL Settings](docs/resources/aclsettings.md)

## List of Actions in Terraform Provider for Dell PowerScale

Actions run one-off operations on demand, for example with `terraform apply -invoke=action.<type>.<name>`.

### Data Protection and Replication

* [SyncIQ Target Break](docs/actions/synciq_target_break.md)
* [SyncIQ Policy Reset](docs/actions/synciq_policy_reset.md)

## Guides

* [SyncIQ Workflow](docs/guides/syncIQ_workflow.md)
* [Adding Asynchronous Operations](docs/guides/aync_resource_info.md)

## Installation and execution of Terraform Provider for Dell PowerScale

## Installation from public repository

The provider will be fetched from the public repository and installed by Terraform automatically.
Create a file called `main.tf` in your workspace with the following contents

```tf
terraform {
  required_providers {
    powerscale = { 
      version = "1.8.4"
      source = "registry.terraform.io/dell/powerscale"
    }
  }
}
```
Then, in that workspace, run
```
terraform init
``` 

## Installation from source code

1. Clone this repo
2. In the root of this repo run
```
make install
```
Then follow [installation from public repo](#installation-from-public-repository)

## Installation without the Terraform Registry (this fork)

This fork carries fixes and features that are not in a Dell release yet. Its builds are published as
[GitHub releases](https://github.com/Le-Syl21/terraform-provider-powerscale/releases), not on the
Terraform Registry, so Terraform has to find them locally. The provider keeps its address,
`dell/powerscale`: your configurations stay the same and move back to the Registry by removing the
local copy once Dell ships the changes.

### 1. Download and check the archive

Get the zip for your platform, the `SHA256SUMS` file and its `.sig` from the release page, then:

```sh
VERSION=1.9.0-rework.1
sha256sum --ignore-missing -c terraform-provider-powerscale_${VERSION}_SHA256SUMS
# on macOS: shasum -a 256 -c, the lines of the files you did not download report as missing
# optional: check the signature (key 7C992616BBBABCA0, also attached to the release)
gpg --import terraform-provider-powerscale_${VERSION}_gpg-public-key.asc
gpg --verify terraform-provider-powerscale_${VERSION}_SHA256SUMS.sig terraform-provider-powerscale_${VERSION}_SHA256SUMS
```

Do not unzip the archive: Terraform reads the zip as is.

### 2. Put it where Terraform looks for it

**For one user:** Terraform always checks the plugins directory of the user, before the Registry.

```sh
# Linux and macOS
mkdir -p ~/.terraform.d/plugins/registry.terraform.io/dell/powerscale
cp terraform-provider-powerscale_${VERSION}_<os>_<arch>.zip ~/.terraform.d/plugins/registry.terraform.io/dell/powerscale/
```

On Windows the directory is `%APPDATA%\terraform.d\plugins\registry.terraform.io\dell\powerscale`.

**For a team or a CI runner:** put the zip in a shared directory with the same
`registry.terraform.io/dell/powerscale/` layout and point Terraform to it from the CLI configuration
(`~/.terraformrc`, `%APPDATA%\terraform.rc` on Windows, or the file named by `TF_CLI_CONFIG_FILE`):

```hcl
provider_installation {
  filesystem_mirror {
    path    = "/opt/terraform/providers"
    include = ["registry.terraform.io/dell/powerscale"]
  }
  direct {
    exclude = ["registry.terraform.io/dell/powerscale"]
  }
}
```

Every other provider is still downloaded from the Registry.

### 3. Pin the version

Fork versions are pre-releases, which Terraform only selects when they are named exactly:

```tf
terraform {
  required_providers {
    powerscale = {
      source  = "dell/powerscale"
      version = "1.9.0-rework.1"
    }
  }
}
```

`terraform init` then reports `Installed dell/powerscale v1.9.0-rework.1 (unauthenticated)`:
Terraform only checks signatures for providers downloaded from a registry, which is why step 1
checks the archive. The lock file records the hash for your platform only; to share it with other
platforms, run `terraform providers lock -fs-mirror=<directory> -platform=linux_amd64 -platform=windows_amd64 …`
with the zips of those platforms in the mirror.

## SSL Certificate Verification

For SSL verifcation on RHEL, these steps can be performed:
* Copy the CA certificate to the `/etc/pki/ca-trust/source/anchors` path of the host by any external means.
* Import the SSL certificate to host by running
```
update-ca-trust extract
```

For SSL verification on Ubuntu, these steps can be performed:
* Copy the CA certificate to the `/etc/ssl/certs` path of the host by any external means.
* Import the SSL certificate to host by running:
 ```
  update-ca-certificates
```

## Releasing, Maintenance and Deprecation

Terraform Provider for Dell Technologies PowerScale follows [Semantic Versioning](https://semver.org/).

New versions will be release regularly if significant changes (bug fix or new feature) are made in the provider.

Released code versions are located on tags in the form of "vx.y.z" where x.y.z corresponds to the version number.

## Documentation

For more detailed information, please refer to [Dell Terraform Providers Documentation](https://dell.github.io/terraform-docs/).

## New to Terraform?
**Here are some helpful links to get you started if you are new to terraform before using our provider:**

- Intro to Terraform: https://developer.hashicorp.com/terraform/intro 
- Providers: https://developer.hashicorp.com/terraform/language/providers 
- Resources: https://developer.hashicorp.com/terraform/language/resources
- Datasources: https://developer.hashicorp.com/terraform/language/data-sources
- Import: https://developer.hashicorp.com/terraform/language/import
- Variables: https://developer.hashicorp.com/terraform/language/values/variables
- Modules: https://developer.hashicorp.com/terraform/language/modules
- State: https://developer.hashicorp.com/terraform/language/state
- Environment Variables: https://developer.hashicorp.com/terraform/cli/config/environment-variables 
