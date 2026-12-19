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
	"terraform-provider-powerscale/powerscale/helper"
	"testing"

	"github.com/hashicorp/go-version"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// testAccActionConfig invokes an action when the trigger is created or its input changes.
// Terraform actions need Terraform 1.14 or later.
var terraform1_14 = version.Must(version.NewVersion("1.14.0"))

func testAccActionConfig(actionType, body, trigger string) string {
	return fmt.Sprintf(`
action "%[1]s" "a" {
  config {
%[2]s
  }
}

resource "terraform_data" "trigger" {
  input = %[3]q
  lifecycle {
    action_trigger {
      events  = [after_create, after_update]
      actions = [action.%[1]s.a]
    }
  }
}
`, actionType, body, trigger)
}

// TestAccSyncIQActions checks the SyncIQ actions against a single cluster: a real reset, and the errors
// of both actions. Breaking a real association needs two clusters: see the layer-8 bench.
func TestAccSyncIQActions(t *testing.T) {
	policy := ProviderConfig + `
resource "powerscale_synciq_policy" "policy" {
	name = "tfaccPolicyReset"
	action = "sync"
	source_root_path = "/ifs/data"
	target_host = "10.10.10.10"
	target_path = "/ifs/tfaccSinkReset"
}
`
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t); testAccSyncIQServiceOn(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(terraform1_14)},
		Steps: []resource.TestStep{
			{
				Config:      ProviderConfig + testAccActionConfig("powerscale_synciq_target_break", `policy = "tfaccNoSuchAssociation"`, "1"),
				ExpectError: regexp.MustCompile(`(?s)Could not read the association "tfaccNoSuchAssociation"`),
			},
			{
				Config:      ProviderConfig + testAccActionConfig("powerscale_synciq_policy_reset", `policy = "tfaccNoSuchPolicy"`, "2"),
				ExpectError: regexp.MustCompile(`Error resetting the SyncIQ policy`),
			},
			{
				Config: policy,
			},
			{
				Config: policy + testAccActionConfig("powerscale_synciq_policy_reset", `policy = powerscale_synciq_policy.policy.name`, "3"),
				Check: func(s *terraform.State) error {
					_, err := helper.GetSyncIQPolicyByID(context.Background(), testAccSessionClient(t),
						s.RootModule().Resources["powerscale_synciq_policy.policy"].Primary.ID)
					return err
				},
			},
		},
	})
}
