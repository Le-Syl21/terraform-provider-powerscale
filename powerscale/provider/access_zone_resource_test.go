/*
Copyright (c) 2023-2024 Dell Inc., or its subsidiaries. All Rights Reserved.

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

	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/bytedance/mockey"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

var mocker *mockey.Mocker
var createMocker *mockey.Mocker

func TestAccAccessZoneResourceCreate(t *testing.T) {
	var accessZoneResourceName = "powerscale_accesszone.zone"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: ProviderConfig + AccessZoneResourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(accessZoneResourceName, "name", "tfaccTestAccessZone3"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "id", "tfaccTestAccessZone3"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "groupnet", "groupnet0"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "path", "/ifs"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "auth_providers.#", "2"),
				),
			},
			// ImportState testing
			{
				ResourceName:            accessZoneResourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"custom_auth_providers"},
			},
			// Update name, path and auth providers, then Read testing
			{
				Config: ProviderConfig + AccessZoneUpdateResourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(accessZoneResourceName, "name", "tfaccTestAccessZone4"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "id", "tfaccTestAccessZone4"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "groupnet", "groupnet0"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "path", "/ifs/home"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "auth_providers.#", "1"),
				),
			},
			// Update name, add auth providers, then Read testing
			{
				Config: ProviderConfig + AccessZoneResourceConfigAddProvider,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(accessZoneResourceName, "name", "tfaccTestAccessZone5"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "id", "tfaccTestAccessZone5"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "groupnet", "groupnet0"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "path", "/ifs/home"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "auth_providers.#", "3"),
				),
			},
			// Update name, reorder auth providers, then Read testing
			{
				Config: ProviderConfig + AccessZoneResourceConfigReorderProvider,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(accessZoneResourceName, "name", "tfaccTestAccessZone5-1"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "id", "tfaccTestAccessZone5-1"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "groupnet", "groupnet0"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "path", "/ifs/home"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "auth_providers.0", "lsa-file-provider:System"),
				),
			},
			// Update to error state
			{
				Config:      ProviderConfig + AccessZoneUpdateResourceConfigError,
				ExpectError: regexp.MustCompile(".*Error editing access zone*."),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccAccessZoneError(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config:      ProviderConfig + AccessZoneErrorResourceConfig,
				ExpectError: regexp.MustCompile(".*Error creating access zone*."),
			},
		},
	})
}

func TestAccAccessZoneResourceAfterCreateGetErr(t *testing.T) {
	var accessZoneResourceName = "powerscale_accesszone.zone"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: ProviderConfig + AccessZoneResourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(accessZoneResourceName, "name", "tfaccTestAccessZone3"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "id", "tfaccTestAccessZone3"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "groupnet", "groupnet0"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "path", "/ifs"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "auth_providers.#", "2"),
				),
			},
			{
				PreConfig: func() {
					if mocker != nil {
						mocker.UnPatch()
					}
					mocker = mockey.Mock(helper.GetAllAccessZones).Return(nil, fmt.Errorf("access zone read mock error")).Build()
				},
				Config:      ProviderConfig + AccessZoneResourceConfig,
				ExpectError: regexp.MustCompile(`.*access zone read mock error*.`),
			},
		},
		CheckDestroy: func(_ *terraform.State) error {
			if mocker != nil {
				mocker.UnPatch()
			}
			return nil
		},
	})
}

func TestAccAccessZoneResourceGetErr(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				PreConfig: func() {
					if mocker != nil {
						mocker.UnPatch()
					}
					if createMocker != nil {
						createMocker.UnPatch()
					}
					createMocker = mockey.Mock(helper.CreateAccessZones).Return(nil).Build()
					mocker = mockey.Mock(helper.GetAllAccessZones).Return(nil, fmt.Errorf("access zone read mock error")).Build()
				},
				Config:      ProviderConfig + AccessZoneResourceConfig,
				ExpectError: regexp.MustCompile(`.*access zone read mock error*.`),
			},
		},
		CheckDestroy: func(_ *terraform.State) error {
			if mocker != nil {
				mocker.UnPatch()
			}
			if createMocker != nil {
				createMocker.UnPatch()
			}
			return nil
		},
	})
}

func TestAccAccessZoneResourceGetImportErr(t *testing.T) {
	var accessZoneResourceName = "powerscale_accesszone.zone"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					if mocker != nil {
						mocker.UnPatch()
					}
					if createMocker != nil {
						createMocker.UnPatch()
					}
				},
				Config: ProviderConfig + AccessZoneResourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(accessZoneResourceName, "name", "tfaccTestAccessZone3"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "id", "tfaccTestAccessZone3"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "groupnet", "groupnet0"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "path", "/ifs"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "auth_providers.#", "2"),
				),
			},
			{
				PreConfig: func() {
					if mocker != nil {
						mocker.UnPatch()
					}
					mocker = mockey.Mock(helper.GetAllAccessZones).Return(nil, fmt.Errorf("access zone read mock error")).Build()
				},
				ResourceName:      accessZoneResourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ExpectError:       regexp.MustCompile(`.*access zone read mock error*.`),
			},
		},
		CheckDestroy: func(_ *terraform.State) error {
			if createMocker != nil {
				createMocker.UnPatch()
			}
			if mocker != nil {
				mocker.UnPatch()
			}
			return nil
		},
	})
}

func TestAccAccessZoneResourceGetImportSpecificErr(t *testing.T) {
	var accessZoneResourceName = "powerscale_accesszone.zone"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					if mocker != nil {
						mocker.UnPatch()
					}
					if createMocker != nil {
						createMocker.UnPatch()
					}
				},
				Config: ProviderConfig + AccessZoneResourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(accessZoneResourceName, "name", "tfaccTestAccessZone3"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "id", "tfaccTestAccessZone3"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "groupnet", "groupnet0"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "path", "/ifs"),
					resource.TestCheckResourceAttr(accessZoneResourceName, "auth_providers.#", "2"),
				),
			},
			{
				PreConfig: func() {
					FunctionMocker = mockey.Mock(helper.GetSpecificZone).Return(nil, fmt.Errorf("access zone read specific mock error")).Build()
				},
				ResourceName:            accessZoneResourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"custom_auth_providers"},
				ExpectError:             regexp.MustCompile(`.*access zone read specific mock error*.`),
			},
		},
	})
}

var tfaccAccessZoneConfig = `
resource "powerscale_accesszone" "tfaccAccessZone" {
	# Required fields
	name = "tfaccAccessZone"
	groupnet = "groupnet0"
	path = "/ifs"
  
	# Optional to apply Auth Providers
	
	custom_auth_providers = ["lsa-file-provider:System", "lsa-local-provider:System"]
  }
`

var AccessZoneResourceConfig = `
resource "powerscale_accesszone" "zone" {
	# Required fields
	name = "tfaccTestAccessZone3"
	groupnet = "groupnet0"
	path = "/ifs"
  
	# Optional to apply Auth Providers
	custom_auth_providers = ["System"]
  }
`

var AccessZoneUpdateResourceConfig = `
resource "powerscale_accesszone" "zone" {
	# Required fields
	name = "tfaccTestAccessZone4"
	groupnet = "groupnet0"
	path = "/ifs/home"
  
	# Optional to apply Auth Providers
	custom_auth_providers = []
  }
`

var AccessZoneResourceConfigAddProvider = `
resource "powerscale_accesszone" "zone" {
	# Required fields
	name = "tfaccTestAccessZone5"
	groupnet = "groupnet0"
	path = "/ifs/home"
  
	# Optional to apply Auth Providers
	custom_auth_providers = ["lsa-local-provider:System", "lsa-file-provider:System"]
  }
`

var AccessZoneResourceConfigReorderProvider = `
resource "powerscale_accesszone" "zone" {
	# Required fields
	name = "tfaccTestAccessZone5-1"
	groupnet = "groupnet0"
	path = "/ifs/home"
  
	# Optional to apply Auth Providers
	custom_auth_providers = ["lsa-file-provider:System", "lsa-local-provider:System"]
  }
`

var AccessZoneErrorResourceConfig = `
resource "powerscale_accesszone" "zone" {
	# Required fields
	name = "tfaccAccessZoneError"
	groupnet = "groupnet0"
	path = "/ifs"
  
	# Optional to apply Auth Providers
	custom_auth_providers = ["System"]
  }

  resource "powerscale_accesszone" "zoneCopy" {
	# Required fields
	name = "tfaccAccessZoneError"
	groupnet = "groupnet0"
	path = "/ifs"
  
	# Optional to apply Auth Providers
	custom_auth_providers = ["System"]

	depends_on = [powerscale_accesszone.zone]
  }
`
var AccessZoneUpdateResourceConfigError = `
resource "powerscale_accesszone" "zone" {
	# Required fields
	name = "tfaccTestAccessZone6"
	groupnet = "groupnet0"
	path = "/some/bad/path/lol"
  
	# Optional to apply Auth Providers
	custom_auth_providers = ["fakeAuthProvider"]
  }
`

// TestAccAccessZoneResourceLifecycle covers a zone on a new directory (create_path), the zone's own
// local provider listed in custom_auth_providers (OneFS creates it with the zone and refuses it in the
// create request), a rename together with a provider change, and a zone deleted outside Terraform.
func TestAccAccessZoneResourceLifecycle(t *testing.T) {
	zoneConfig := func(name string) string {
		return ProviderConfig + fmt.Sprintf(`
resource "powerscale_accesszone" "lifecycle" {
	name                  = "%[1]s"
	groupnet              = "groupnet0"
	path                  = "/ifs/tfaccZoneLifecycle"
	create_path           = true
	custom_auth_providers = ["lsa-local-provider:%[1]s", "lsa-file-provider:System"]
}
`, name)
	}
	name := "powerscale_accesszone.lifecycle"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: func(_ *terraform.State) error {
			// OneFS keeps the base directory of a deleted zone.
			_, _, _ = testAccSessionClient(t).PscaleOpenAPIClient.NamespaceApi.
				DeleteDirectory(context.Background(), "ifs/tfaccZoneLifecycle").Recursive(true).Execute()
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: zoneConfig("tfaccZoneLifecycle"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "auth_providers.#", "2"),
					resource.TestCheckResourceAttr(name, "auth_providers.0", "lsa-local-provider:tfaccZoneLifecycle"),
					resource.TestCheckResourceAttr(name, "create_path", "true"),
					resource.TestCheckResourceAttr(name, "force_overlap", "false"),
				),
			},
			// OneFS renames the local provider with the zone.
			{
				Config: zoneConfig("tfaccZoneLifecycle2"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "name", "tfaccZoneLifecycle2"),
					resource.TestCheckResourceAttr(name, "auth_providers.0", "lsa-local-provider:tfaccZoneLifecycle2"),
				),
			},
			// Deleted outside Terraform: the plan re-creates it instead of failing.
			{
				PreConfig: func() {
					_, err := testAccSessionClient(t).PscaleOpenAPIClient.ZonesApi.
						DeleteZonesv3Zone(context.Background(), "tfaccZoneLifecycle2").Execute()
					if err != nil {
						t.Fatalf("could not delete the zone outside Terraform: %v", err)
					}
				},
				Config: zoneConfig("tfaccZoneLifecycle2"),
				Check:  resource.TestCheckResourceAttr(name, "auth_providers.0", "lsa-local-provider:tfaccZoneLifecycle2"),
			},
			{
				ResourceName:            name,
				ImportState:             true,
				ImportStateId:           "tfaccZoneLifecycle2",
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"create_path"},
			},
		},
	})
}

// TestAccAccessZoneResourceSettings sets the zone settings, changes them, puts the OneFS defaults back,
// and checks that settings left out of the configuration keep their cluster value.
func TestAccAccessZoneResourceSettings(t *testing.T) {
	zoneConfig := func(settings string) string {
		return ProviderConfig + fmt.Sprintf(`
resource "powerscale_accesszone" "settings" {
	name        = "tfaccZoneSettings"
	groupnet    = "groupnet0"
	path        = "/ifs/tfaccZoneSettings"
	create_path = true
%s
}
`, settings)
	}
	name := "powerscale_accesszone.settings"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: func(_ *terraform.State) error {
			_, _, _ = testAccSessionClient(t).PscaleOpenAPIClient.NamespaceApi.
				DeleteDirectory(context.Background(), "ifs/tfaccZoneSettings").Recursive(true).Execute()
			return nil
		},
		Steps: []resource.TestStep{
			// Validated at plan time (OneFS accepts an octal mask up to 777).
			{
				Config:      zoneConfig("home_directory_umask = 512"),
				ExpectError: regexp.MustCompile(`must be between 0 and 511`),
			},
			// No setting configured: OneFS defaults.
			{
				Config: zoneConfig(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "home_directory_umask", "63"),
					resource.TestCheckResourceAttr(name, "cache_entry_expiry", "14400"),
					resource.TestCheckResourceAttr(name, "ifs_restricted.#", "0"),
				),
			},
			{
				Config: zoneConfig(`
	home_directory_umask        = 18
	skeleton_directory          = "/usr/share/skel"
	cache_entry_expiry          = 3600
	negative_cache_entry_expiry = 120
	map_untrusted               = "TFACC"
	netbios_name                = "TFACCZONE"
	ifs_restricted              = [{ id = "UID:0" }]
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "home_directory_umask", "18"),
					resource.TestCheckResourceAttr(name, "cache_entry_expiry", "3600"),
					resource.TestCheckResourceAttr(name, "negative_cache_entry_expiry", "120"),
					resource.TestCheckResourceAttr(name, "map_untrusted", "TFACC"),
					resource.TestCheckResourceAttr(name, "netbios_name", "TFACCZONE"),
					resource.TestCheckResourceAttr(name, "ifs_restricted.0.name", "root"),
					resource.TestCheckResourceAttr(name, "ifs_restricted.0.type", "user"),
				),
			},
			// Unconfigured settings keep the cluster value.
			{
				Config: zoneConfig(`
	cache_entry_expiry = 3600
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "home_directory_umask", "18"),
					resource.TestCheckResourceAttr(name, "netbios_name", "TFACCZONE"),
					resource.TestCheckResourceAttr(name, "ifs_restricted.#", "1"),
				),
			},
			// Back to the OneFS defaults.
			{
				Config: zoneConfig(`
	home_directory_umask        = 63
	cache_entry_expiry          = 14400
	negative_cache_entry_expiry = 60
	map_untrusted               = ""
	netbios_name                = ""
	ifs_restricted              = []
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "home_directory_umask", "63"),
					resource.TestCheckResourceAttr(name, "map_untrusted", ""),
					resource.TestCheckResourceAttr(name, "ifs_restricted.#", "0"),
				),
			},
		},
	})
}

// Zone-aware quotas (OneFS 9.16 and later): a quota in the zone is changed and deleted through the 9.16 API.
func TestAccAccessZoneResourceZoneAware(t *testing.T) {
	if version, err := testAccSessionClient(t).GetOnefsVersion(); err != nil || version.IsLessThan("9.16.0") {
		t.Skip("zone-aware quotas need OneFS 9.16 or later")
	}
	config := func(quotaAware bool, snapshotAware bool, hard int) string {
		return ProviderConfig + fmt.Sprintf(`
resource "powerscale_accesszone" "aware" {
	name                = "tfaccZoneAware"
	groupnet            = "groupnet0"
	path                = "/ifs/tfaccZoneAware"
	create_path         = true
	quota_zone_aware    = %t
	snapshot_zone_aware = %t
}
resource "powerscale_filesystem" "aware" {
	directory_path = "/ifs/tfaccZoneAware"
	name           = "quota"
	owner          = { name = "admin" }
	group          = { name = "admin" }
	depends_on     = [powerscale_accesszone.aware]
}
resource "powerscale_quota" "aware" {
	path              = powerscale_filesystem.aware.full_path
	type              = "directory"
	zone              = powerscale_accesszone.aware.name
	include_snapshots = false
	thresholds        = { hard = %d }
}
data "powerscale_accesszone" "aware" {
	filter {
		names = [powerscale_accesszone.aware.name]
	}
	depends_on = [powerscale_quota.aware]
}
`, quotaAware, snapshotAware, hard)
	}
	zone, quota := "powerscale_accesszone.aware", "powerscale_quota.aware"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: func(_ *terraform.State) error {
			_, _, _ = testAccSessionClient(t).PscaleOpenAPIClient.NamespaceApi.
				DeleteDirectory(context.Background(), "ifs/tfaccZoneAware").Recursive(true).Execute()
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: config(true, false, 4194304),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(zone, "quota_zone_aware", "true"),
					resource.TestCheckResourceAttr(zone, "snapshot_zone_aware", "false"),
					resource.TestCheckResourceAttr(quota, "zone", "tfaccZoneAware"),
					resource.TestCheckResourceAttr("data.powerscale_accesszone.aware", "access_zones_details.0.quota_zone_aware", "true"),
				),
			},
			// OneFS 9.16 only finds the quota of a zone-aware zone for an update through its 9.16 API
			{
				Config: config(true, true, 5242880),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(zone, "snapshot_zone_aware", "true"),
					resource.TestCheckResourceAttr(quota, "thresholds.hard", "5242880"),
				),
			},
			{
				ResourceName:            zone,
				ImportState:             true,
				ImportStateId:           "tfaccZoneAware",
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"create_path", "custom_auth_providers"},
			},
			{
				ResourceName: quota,
				ImportState:  true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					return "tfaccZoneAware:" + s.RootModule().Resources[quota].Primary.ID, nil
				},
				ImportStateVerify: true,
			},
			// OneFS keeps quota_zone_aware while the zone has quotas
			{
				Config:      config(false, true, 5242880),
				ExpectError: regexp.MustCompile(`Cannot disable quota_zone_aware\s+while quotas exist`),
			},
			{
				Config: config(true, true, 5242880),
				Check:  resource.TestCheckResourceAttr(zone, "quota_zone_aware", "true"),
			},
		},
	})
}
