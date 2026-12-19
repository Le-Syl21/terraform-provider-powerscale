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
	powerscale "dell/powerscale-go-client"
	"fmt"
	"regexp"
	"testing"

	"terraform-provider-powerscale/powerscale/helper"

	"github.com/bytedance/mockey"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// testAccSyncIQServiceOn turns the SyncIQ service on: OneFS only deletes a policy while it runs.
func testAccSyncIQServiceOn(t *testing.T) {
	t.Helper()
	on := "on"
	if err := helper.UpdateSyncIQGlobalSettings(context.Background(), testAccSessionClient(t),
		powerscale.V16SyncSettingsExtended{Service: &on}); err != nil {
		t.Fatalf("cannot turn the SyncIQ service on: %v", err)
	}
}

const testAccSyncIQPolicyConfig = `
resource "powerscale_synciq_policy" "policy" {
	name = "tfaccPolicyL8"
	action = "sync"
	source_root_path = "/ifs/data"
	target_host = "10.10.10.10"
	target_path = "/ifs/tfaccSinkL8"
}
`

// TestAccSyncIQPolicyDeletedOutOfBand - a policy deleted outside Terraform is planned again, not an error.
func TestAccSyncIQPolicyDeletedOutOfBand(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t); testAccSyncIQServiceOn(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: ProviderConfig + testAccSyncIQPolicyConfig},
			{
				PreConfig: func() {
					c := testAccSessionClient(t)
					id, err := helper.GetSyncIQPolicyIDByName(context.Background(), c, "tfaccPolicyL8")
					if err != nil {
						t.Fatal(err)
					}
					if err := helper.DeleteSyncIQPolicy(context.Background(), c, id); err != nil {
						t.Fatal(err)
					}
					if err := helper.WaitSyncIQPolicyDeleted(context.Background(), c, id); err != nil {
						t.Fatal(err)
					}
				},
				Config: ProviderConfig + testAccSyncIQPolicyConfig,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("powerscale_synciq_policy.policy", plancheck.ResourceActionCreate)},
				},
			},
		},
	})
}

// TestAccSyncIQPolicyDeleteNeedsService - OneFS deletes a policy in the background, and only while the SyncIQ
// service runs: if the service is off while the destroy waits for the policy to go, the destroy says so.
func TestAccSyncIQPolicyDeleteNeedsService(t *testing.T) {
	var mocks []*mockey.Mocker
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t); testAccSyncIQServiceOn(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: ProviderConfig + testAccSyncIQPolicyConfig},
			{
				PreConfig: func() {
					off := "off"
					mocks = append(mocks,
						mockey.Mock(helper.DeleteSyncIQPolicy).Return(nil).Build(),
						mockey.Mock(helper.GetSyncIQGlobalSettings).Return(&powerscale.V16SyncSettings{
							Settings: &powerscale.V16SyncSettingsSettings{Service: &off}}, nil).Build())
				},
				Config:      ProviderConfig + testAccSyncIQPolicyConfig,
				Destroy:     true,
				ExpectError: regexp.MustCompile(`the SyncIQ service is off`),
			},
			{
				PreConfig: func() {
					for _, m := range mocks {
						m.UnPatch()
					}
				},
				Config: ProviderConfig + testAccSyncIQPolicyConfig,
			},
		},
	})
}

// TestAccSyncIQPeerCertificateImportAndDelete - after an import the configured path is adopted in place; a
// certificate deleted outside Terraform is planned again.
func TestAccSyncIQPeerCertificateImportAndDelete(t *testing.T) {
	cfg := ProviderConfig + getPeerCertProvisionerConfig() + `
resource "powerscale_synciq_peer_certificate" "test" {
	path = terraform_data.certificate.output.cert
	name = "tfaccTestL8"
	description = "Tfacc Test"
}
`
	addr := "powerscale_synciq_peer_certificate.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: cfg},
			{
				Config: ProviderConfig + `
resource "powerscale_synciq_peer_certificate" "nopath" {
	name = "tfaccNoPath"
}
`,
				ExpectError: regexp.MustCompile(`path is needed to install the SyncIQ peer certificate`),
				PlanOnly:    true,
			},
			{
				Config:            cfg,
				ResourceName:      addr,
				ImportState:       true,
				ImportStateId:     "tfaccTestL8",
				ImportStateVerify: true,
				// OneFS keeps no file path: an import cannot know it (the configured one is adopted in place)
				ImportStateVerifyIgnore: []string{"path"},
			},
			{
				PreConfig: func() {
					c := testAccSessionClient(t)
					certs, err := helper.ListPeerCerts(context.Background(), c)
					if err != nil {
						t.Fatal(err)
					}
					for _, x := range certs.Certificates {
						if x.Name == "tfaccTestL8" {
							if err := helper.DeletePeerCert(context.Background(), c, x.Id); err != nil {
								t.Fatal(err)
							}
						}
					}
				},
				Config: cfg,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionCreate)},
				},
			},
		},
	})
}

// TestAccSynciqRulesResourceDestroyDeletesRules - destroying the rules resource leaves no rule active.
func TestAccSynciqRulesResourceDestroyDeletesRules(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: func(*terraform.State) error {
			rules, err := helper.GetAllSyncIQRules(context.Background(), testAccSessionClient(t))
			if err != nil {
				return err
			}
			if len(rules.Rules) != 0 {
				return fmt.Errorf("%d rule(s) still active after the destroy", len(rules.Rules))
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: ProviderConfig + `
resource "powerscale_synciq_rules" "all" {
	bandwidth_rules = [
		{
			limit       = 10000
			description = "tfacc bandwidth"
		},
	]
	file_count_rules = [
		{
			limit       = 100
			description = "tfacc files"
		},
	]
}
`,
			},
		},
	})
}
