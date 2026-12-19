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

package provider

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"terraform-provider-powerscale/powerscale/helper"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// TestAccSyncIQPolicyPasswordWriteOnly - the target password is sent, never stored.
func TestAccSyncIQPolicyPasswordWriteOnly(t *testing.T) {
	cfg := func(version int) string {
		return ProviderConfig + fmt.Sprintf(`
resource "powerscale_synciq_policy" "policy" {
	name = "tfaccPolicyL8"
	action = "sync"
	source_root_path = "/ifs/data"
	target_host = "10.10.10.10"
	target_path = "/ifs/tfaccSinkL8"
	password_wo = "tfacc-target-secret"
	password_wo_version = %d
}
`, version)
	}
	passwordSet := func(s *terraform.State) error {
		c := testAccSessionClient(t)
		p, err := helper.GetSyncIQPolicyByID(context.Background(), c, s.RootModule().Resources["powerscale_synciq_policy.policy"].Primary.ID)
		if err != nil {
			return err
		}
		if p.Policies[0].PasswordSet == nil || !*p.Policies[0].PasswordSet {
			return fmt.Errorf("OneFS says no password is set")
		}
		return nil
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t); testAccSyncIQServiceOn(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: cfg(1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("powerscale_synciq_policy.policy", "password_wo"),
					resource.TestCheckNoResourceAttr("powerscale_synciq_policy.policy", "password"),
					resource.TestCheckResourceAttr("powerscale_synciq_policy.policy", "password_wo_version", "1"),
					passwordSet,
				),
			},
			{
				Config: cfg(2),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("powerscale_synciq_policy.policy", plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("powerscale_synciq_policy.policy", "password_wo_version", "2"),
					passwordSet,
				),
			},
		},
	})
}

// testAccServerCertProvisionerConfig makes a self-signed certificate and its key on the cluster.
func testAccServerCertProvisionerConfig() string {
	return fmt.Sprintf(`
locals {
	sc_dir  = "/ifs/testAccServerCertDir"
	sc_key  = "${local.sc_dir}/key.pem"
	sc_cert = "${local.sc_dir}/cert.pem"
}

resource "terraform_data" "server_cert" {
	connection {
		type     = "ssh"
		user     = "%s"
		password = "%s"
		host     = "%s"
		port     = %s
	}
	input = {
		dir  = local.sc_dir
		cert = local.sc_cert
		key  = local.sc_key
	}
	provisioner "remote-exec" {
		inline = [
			"rm -rf ${local.sc_dir}",
			"mkdir -m 700 ${local.sc_dir}",
			"openssl req -x509 -days 365 -newkey rsa:2048 -keyout ${local.sc_key} -out ${local.sc_cert} -nodes -subj /CN=tfacc-siq",
		]
	}
	provisioner "remote-exec" {
		when   = destroy
		inline = ["rm -rf ${self.output.dir}"]
	}
}
`, powerscaleUsername, powerscalePassword, powerScaleSSHIP, powerscaleSSHPort)
}

// TestAccCertificateStoreResources - SyncIQ server certificate and certificate authority: create, data sources,
// import by name, rename, deleted out of band.
func TestAccCertificateStoreResources(t *testing.T) {
	cfg := func(suffix, desc string) string {
		return ProviderConfig + testAccServerCertProvisionerConfig() + fmt.Sprintf(`
resource "powerscale_synciq_server_certificate" "sc" {
	path        = terraform_data.server_cert.output.cert
	key_path    = terraform_data.server_cert.output.key
	name        = "tfaccSrv%[1]s"
	description = "%[2]s"
}

resource "powerscale_certificate_authority" "ca" {
	path        = terraform_data.server_cert.output.cert
	name        = "tfaccCA%[1]s"
	description = "%[2]s"
}

data "powerscale_synciq_server_certificate" "sc" {
	filter {
		name = powerscale_synciq_server_certificate.sc.name
	}
}

data "powerscale_certificate_authority" "ca" {
	filter {
		name = powerscale_certificate_authority.ca.name
	}
}
`, suffix, desc)
	}
	deleteOOB := func(store helper.CertificateStore, name string) func() {
		return func() {
			c := testAccSessionClient(t)
			info, err := store.FindByName(context.Background(), c, name)
			if err != nil || info == nil {
				t.Fatalf("cannot find %s %s: %v", store.Kind, name, err)
			}
			if err := store.Delete(context.Background(), c, info.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// before anything exists: the last step's configuration must keep the provisioner, whose destroy
			// removes the files
			{
				Config: ProviderConfig + `
resource "powerscale_synciq_server_certificate" "bad" {
	path = "/ifs/testAccServerCertDir/missing.pem"
}
`,
				ExpectError: regexp.MustCompile(`key_path is needed to install the SyncIQ server certificate`),
				PlanOnly:    true,
			},
			{
				Config: cfg("", "tfacc one"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("powerscale_synciq_server_certificate.sc", "subject", "CN=tfacc-siq"),
					resource.TestCheckResourceAttr("powerscale_synciq_server_certificate.sc", "status", "valid"),
					resource.TestCheckResourceAttr("powerscale_certificate_authority.ca", "issuer", "CN=tfacc-siq"),
					resource.TestCheckResourceAttr("data.powerscale_synciq_server_certificate.sc", "certificates.#", "1"),
					resource.TestCheckResourceAttr("data.powerscale_synciq_server_certificate.sc", "certificates.0.description", "tfacc one"),
					resource.TestCheckResourceAttr("data.powerscale_certificate_authority.ca", "certificates.#", "1"),
					resource.TestCheckNoResourceAttr("powerscale_synciq_server_certificate.sc", "key_password_wo"),
				),
			},
			{
				ResourceName:            "powerscale_synciq_server_certificate.sc",
				ImportState:             true,
				ImportStateId:           "tfaccSrv",
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"path", "key_path"},
			},
			{
				ResourceName:            "powerscale_certificate_authority.ca",
				ImportState:             true,
				ImportStateId:           "tfaccCA",
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"path"},
			},
			{
				Config: cfg("B", "tfacc two"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("powerscale_synciq_server_certificate.sc", plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction("powerscale_certificate_authority.ca", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("powerscale_synciq_server_certificate.sc", "name", "tfaccSrvB"),
					resource.TestCheckResourceAttr("powerscale_certificate_authority.ca", "description", "tfacc two"),
				),
			},
			{
				PreConfig: func() {
					deleteOOB(helper.SyncIQServerCertificates, "tfaccSrvB")()
					deleteOOB(helper.CertificateAuthorities, "tfaccCAB")()
				},
				Config: cfg("B", "tfacc two"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("powerscale_synciq_server_certificate.sc", plancheck.ResourceActionCreate),
						plancheck.ExpectResourceAction("powerscale_certificate_authority.ca", plancheck.ResourceActionCreate),
					},
				},
			},
		},
	})
}

// TestAccSyncIQTargetPolicyDataSource - the target policy data source reads, and filters by name.
func TestAccSyncIQTargetPolicyDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: ProviderConfig + `
data "powerscale_synciq_target_policy" "all" {
}
data "powerscale_synciq_target_policy" "none" {
	filter {
		name = "tfaccNoSuchPolicy"
	}
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.powerscale_synciq_target_policy.all", "policies.#"),
					resource.TestCheckResourceAttr("data.powerscale_synciq_target_policy.none", "policies.#", "0"),
				),
			},
		},
	})
}

// TestAccSyncIQGlobalSettingsTargetPassword sets, keeps, then removes the password the cluster
// requires as a SyncIQ target.
func TestAccSyncIQGlobalSettingsTargetPassword(t *testing.T) {
	const name = "powerscale_synciq_global_settings.test"
	cfg := func(body string) string {
		return ProviderConfig + `
resource "powerscale_synciq_global_settings" "test" {
` + body + `
}
`
	}
	passwordSet := func(want bool) resource.TestCheckFunc {
		return func(*terraform.State) error {
			s, err := helper.GetSyncIQGlobalSettings(context.Background(), testAccSessionClient(t))
			if err != nil {
				return err
			}
			if got := s.Settings.PasswordSet != nil && *s.Settings.PasswordSet; got != want {
				return fmt.Errorf("OneFS password_set = %v, want %v", got, want)
			}
			return nil
		}
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: cfg(`password_wo = "tfacc-target-secret"
	password_wo_version = 1`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(name, "password_wo"),
					resource.TestCheckResourceAttr(name, "password_wo_version", "1"),
					resource.TestCheckResourceAttr(name, "password_set", "true"),
					passwordSet(true),
				),
			},
			{
				// Unchanged version: nothing to send, nothing planned.
				Config: cfg(`password_wo = "another-secret"
	password_wo_version = 1`),
				PlanOnly: true,
			},
			{
				// New version without password_wo: the password is removed.
				Config: cfg(`password_wo_version = 2`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "password_set", "false"),
					passwordSet(false),
				),
			},
			{
				Config: cfg(`password_wo = "<null>"
	password_wo_version = 3`),
				ExpectError: regexp.MustCompile(`(?s)password_wo.*<null>`),
			},
			{
				// Neither attribute: the password is left as it is.
				Config: cfg(`rpo_alerts = true`),
				Check:  passwordSet(false),
			},
		},
	})
}
