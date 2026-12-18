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
	"fmt"
	"os"
	"regexp"
	"terraform-provider-powerscale/powerscale/helper"
	"testing"

	"github.com/bytedance/mockey"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The cloud tests need a reachable S3 target, e.g. the S3 service of a second cluster:
// POWERSCALE_CLOUD_URI (https://host:9021), POWERSCALE_CLOUD_USER (access ID) and POWERSCALE_CLOUD_KEY (secret).
func cloudTestVariables(t *testing.T) config.Variables {
	uri, user, key := os.Getenv("POWERSCALE_CLOUD_URI"), os.Getenv("POWERSCALE_CLOUD_USER"), os.Getenv("POWERSCALE_CLOUD_KEY")
	if uri == "" || user == "" || key == "" {
		t.Skip("POWERSCALE_CLOUD_URI, POWERSCALE_CLOUD_USER and POWERSCALE_CLOUD_KEY are needed for the cloud tests")
	}
	return config.Variables{
		"cloud_uri":  config.StringVariable(uri),
		"cloud_user": config.StringVariable(user),
		"cloud_key":  config.StringVariable(key),
	}
}

const cloudVariables = `
variable "cloud_uri" {
  type = string
}
variable "cloud_user" {
  type = string
}
variable "cloud_key" {
  type      = string
  sensitive = true
}
`

func cloudAccountConfig(name string, keyVersion int, ack bool) string {
	return cloudVariables + fmt.Sprintf(`
resource "powerscale_cloud_account" "test" {
  name                     = %q
  type                     = "ecs"
  uri                      = var.cloud_uri
  account_username         = var.cloud_user
  key_wo                   = var.cloud_key
  key_wo_version           = %d
  skip_ssl_validation      = true
  acknowledge_force_delete = %t
}
`, name, keyVersion, ack)
}

func cloudPoolConfig(account, pool, desc string, ack bool) string {
	return cloudAccountConfig(account, 1, ack) + fmt.Sprintf(`
resource "powerscale_cloud_pool" "test" {
  name                     = %q
  type                     = "ecs"
  accounts                 = [powerscale_cloud_account.test.name]
  description              = %q
  acknowledge_force_delete = %t
}
`, pool, desc, ack)
}

func TestAccCloudAccountPoolResource(t *testing.T) {
	vars := cloudTestVariables(t)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:          ProviderConfig + cloudPoolConfig("tfacc_cloud_account", "tfacc_cloud_pool", "first", true),
				ConfigVariables: vars,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("powerscale_cloud_account.test", "id", "tfacc_cloud_account"),
					resource.TestCheckResourceAttr("powerscale_cloud_account.test", "type", "ecs"),
					resource.TestCheckNoResourceAttr("powerscale_cloud_account.test", "key_wo"),
					resource.TestCheckResourceAttr("powerscale_cloud_pool.test", "accounts.0", "tfacc_cloud_account"),
					resource.TestCheckResourceAttr("powerscale_cloud_pool.test", "description", "first"),
				),
			},
			// rename both in place, change the description
			{
				Config:          ProviderConfig + cloudPoolConfig("tfacc_cloud_account2", "tfacc_cloud_pool2", "second", true),
				ConfigVariables: vars,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("powerscale_cloud_account.test", "id", "tfacc_cloud_account2"),
					resource.TestCheckResourceAttr("powerscale_cloud_pool.test", "id", "tfacc_cloud_pool2"),
					resource.TestCheckResourceAttr("powerscale_cloud_pool.test", "accounts.0", "tfacc_cloud_account2"),
					resource.TestCheckResourceAttr("powerscale_cloud_pool.test", "description", "second"),
				),
			},
			{
				ResourceName:      "powerscale_cloud_account.test",
				ImportState:       true,
				ImportStateId:     "tfacc_cloud_account2",
				ImportStateVerify: true,
				// pool is set by another resource (the pool, renamed in step 2): the state sees it at the next refresh
				ImportStateVerifyIgnore: []string{"key_wo_version", "acknowledge_force_delete", "pool"},
				ConfigVariables:         vars,
			},
			{
				ResourceName:            "powerscale_cloud_pool.test",
				ImportState:             true,
				ImportStateId:           "tfacc_cloud_pool2",
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"acknowledge_force_delete"},
				ConfigVariables:         vars,
			},
			{
				Config: ProviderConfig + cloudPoolConfig("tfacc_cloud_account2", "tfacc_cloud_pool2", "second", true) + `
data "powerscale_cloud_account" "test" {
  filter {
    names = [powerscale_cloud_account.test.name]
  }
}
data "powerscale_cloud_pool" "test" {
  filter {
    names = [powerscale_cloud_pool.test.name]
  }
}
`,
				ConfigVariables: vars,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.powerscale_cloud_account.test", "accounts.#", "1"),
					resource.TestCheckResourceAttr("data.powerscale_cloud_account.test", "accounts.0.pool", "tfacc_cloud_pool2"),
					resource.TestCheckResourceAttr("data.powerscale_cloud_pool.test", "pools.#", "1"),
					resource.TestCheckResourceAttr("data.powerscale_cloud_pool.test", "pools.0.description", "second"),
				),
			},
			// a new key version sends the key again
			{
				Config:          ProviderConfig + cloudAccountConfig("tfacc_cloud_account2", 2, true),
				ConfigVariables: vars,
				Check:           resource.TestCheckResourceAttr("powerscale_cloud_account.test", "key_wo_version", "2"),
			},
		},
	})
}

func TestAccCloudAccountResourceDestroyNeedsAck(t *testing.T) {
	vars := cloudTestVariables(t)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:          ProviderConfig + cloudPoolConfig("tfacc_cloud_account3", "tfacc_cloud_pool3", "", false),
				ConfigVariables: vars,
			},
			{
				Config:          ProviderConfig + cloudPoolConfig("tfacc_cloud_account3", "tfacc_cloud_pool3", "", false),
				ConfigVariables: vars,
				Destroy:         true,
				ExpectError:     regexp.MustCompile(`acknowledge_force_delete`),
			},
			// the end-of-test destroy then succeeds
			{
				Config:          ProviderConfig + cloudPoolConfig("tfacc_cloud_account3", "tfacc_cloud_pool3", "", true),
				ConfigVariables: vars,
			},
		},
	})
}

func TestAccCloudAccountResourceErrors(t *testing.T) {
	vars := cloudTestVariables(t)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: ProviderConfig + cloudVariables + `
resource "powerscale_cloud_account" "test" {
  name             = "tfacc_cloud_account4"
  type             = "ecs"
  uri              = var.cloud_uri
  account_username = var.cloud_user
}
`,
				ConfigVariables: vars,
				ExpectError:     regexp.MustCompile(`key_wo is needed to create a cloud account`),
			},
			{
				PreConfig: func() {
					if FunctionMocker != nil {
						FunctionMocker.Release()
					}
					FunctionMocker = mockey.Mock(helper.CreateCloudAccount).Return(fmt.Errorf("mock error")).Build()
				},
				Config:          ProviderConfig + cloudAccountConfig("tfacc_cloud_account4", 1, true),
				ConfigVariables: vars,
				ExpectError:     regexp.MustCompile(`mock error`),
			},
		},
	})
	if FunctionMocker != nil {
		FunctionMocker.Release()
	}
}

func TestAccCloudSettingsResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: ProviderConfig + `
resource "powerscale_cloud_settings" "test" {
  default_writeback_frequency = 36000
  default_cache_read_ahead    = "full"
}
data "powerscale_cloud_settings" "test" {
  depends_on = [powerscale_cloud_settings.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("powerscale_cloud_settings.test", "default_writeback_frequency", "36000"),
					resource.TestCheckResourceAttr("powerscale_cloud_settings.test", "default_cache_read_ahead", "full"),
					resource.TestCheckResourceAttr("data.powerscale_cloud_settings.test", "default_writeback_frequency", "36000"),
				),
			},
			{
				ResourceName:      "powerscale_cloud_settings.test",
				ImportState:       true,
				ImportStateId:     "cloud_settings",
				ImportStateVerify: true,
			},
			// OneFS defaults back: destroy leaves the settings as they are
			{
				Config: ProviderConfig + `
resource "powerscale_cloud_settings" "test" {
  default_writeback_frequency = 32400
  default_cache_read_ahead    = "partial"
}
`,
				Check: resource.TestCheckResourceAttr("powerscale_cloud_settings.test", "default_writeback_frequency", "32400"),
			},
		},
	})
}
