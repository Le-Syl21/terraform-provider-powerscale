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
	powerscale "dell/powerscale-go-client"
	"fmt"
	"regexp"
	"strconv"
	"terraform-provider-powerscale/powerscale/helper"
	"testing"
	"time"

	"github.com/bytedance/mockey"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

var snapMocker *mockey.Mocker
var createSnapMocker *mockey.Mocker

// snapshotExpires is the expiry recorded by one step of TestAccSnapshotResourceA, compared by the next one
var snapshotExpires string

// snapshotNewExpiry is the expiry TestAccSnapshotResourceA sets with expires: three days from now
var snapshotNewExpiry = strconv.FormatInt(time.Now().Unix()+3*86400, 10)

func TestAccSnapshotResourceA(t *testing.T) {
	var snapshotResourceName = "powerscale_snapshot.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create with set_expires: the expiry is set from it, set_expires is not stored
			{
				Config: ProviderConfig + SnapshotResourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(snapshotResourceName, "path", "/ifs/tfacc_file_system_test"),
					resource.TestCheckNoResourceAttr(snapshotResourceName, "set_expires"),
					func(st *terraform.State) error {
						attrs := st.RootModule().Resources[snapshotResourceName].Primary.Attributes
						created, _ := strconv.ParseInt(attrs["created"], 10, 64)
						expires, _ := strconv.ParseInt(attrs["expires"], 10, 64)
						// set_expires counts from the apply, created is the cluster clock
						if d := expires - created - 86400; d < -300 || d > 300 {
							return fmt.Errorf("expires %d is not one day after created %d", expires, created)
						}
						snapshotExpires = attrs["expires"]
						return nil
					},
				),
			},
			// Rename and change set_expires: write-only, it only counts at creation, the expiry does not move
			{
				Config: ProviderConfig + SnapshotResourceConfigUpdate,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(snapshotResourceName, "name", "tfacc_snapshot_1"),
					resource.TestCheckNoResourceAttr(snapshotResourceName, "set_expires"),
					resource.TestCheckResourceAttrPtr(snapshotResourceName, "expires", &snapshotExpires),
				),
			},
			// Move the expiry with expires
			{
				Config: ProviderConfig + SnapshotResourceConfigExpires,
				Check:  resource.TestCheckResourceAttr(snapshotResourceName, "expires", snapshotNewExpiry),
			},
			// Rename only, expires left out: the expiry is kept
			{
				Config: ProviderConfig + SnapshotResourceConfigRename,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(snapshotResourceName, "name", "tfacc_snapshot_2"),
					resource.TestCheckResourceAttr(snapshotResourceName, "expires", snapshotNewExpiry),
				),
			},
			// Import: nothing to ignore, set_expires is never in the state
			{
				ResourceName:      snapshotResourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Changing the path takes a new snapshot
			{
				Config:             ProviderConfig + SnapshotResourceConfigUpdateErrorPathModify,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectResourceAction(snapshotResourceName, plancheck.ResourceActionReplace)},
				},
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccSnapshotResourceCreateError(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				PreConfig: func() {
					if snapMocker != nil {
						snapMocker.UnPatch()
					}
					if createSnapMocker != nil {
						createSnapMocker.UnPatch()
					}
					createSnapMocker = mockey.Mock(helper.CreateSnapshot).Return(nil, fmt.Errorf("mock error")).Build()
				},
				Config:      ProviderConfig + SnapshotResourceConfig,
				ExpectError: regexp.MustCompile(`.*Error creating snapshot*.`),
			},
		},
	})
}

func TestAccSnapshotResourceMapperError(t *testing.T) {
	create := powerscale.Createv1SnapshotSnapshotResponse{
		Id: 3,
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				PreConfig: func() {
					if snapMocker != nil {
						snapMocker.UnPatch()
					}
					if createSnapMocker != nil {
						createSnapMocker.UnPatch()
					}
					createSnapMocker = mockey.Mock(helper.CreateSnapshot).Return(&create, nil).Build()
					snapMocker = mockey.Mock(helper.SnapshotResourceDetailMapper).Return(nil, fmt.Errorf("mock error")).Build()
				},
				Config:      ProviderConfig + SnapshotResourceConfig,
				ExpectError: regexp.MustCompile(`.*Could not create snapshot*.`),
			},
		},
	})
}

func TestAccSnapshotResourceReadAndUpdateError(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create
			{
				PreConfig: func() {
					if snapMocker != nil {
						snapMocker.UnPatch()
					}
					if createSnapMocker != nil {
						createSnapMocker.UnPatch()
					}
				},
				Config: ProviderConfig + SnapshotResourceConfig,
			},
			// Read Error
			{
				PreConfig: func() {
					snapMocker = mockey.Mock(helper.GetSpecificSnapshot).Return(nil, fmt.Errorf("mock error")).Build()
				},
				Config:      ProviderConfig + SnapshotResourceConfig,
				ExpectError: regexp.MustCompile(`.*Error getting the list of snapshots*.`),
			},
			// Update Error
			{
				PreConfig: func() {
					if snapMocker != nil {
						snapMocker.UnPatch()
					}
					if createSnapMocker != nil {
						createSnapMocker.UnPatch()
					}
					snapMocker = mockey.Mock(helper.ModifySnapshot).Return(fmt.Errorf("mock error")).Build()
				},
				Config:      ProviderConfig + SnapshotResourceConfigUpdate,
				ExpectError: regexp.MustCompile(`.*Error editing snapshot*.`),
			},
			// Update Error
			// Delete testing automatically occurs in TestCase
		},
		// the ModifySnapshot mock must not outlive this test (it broke the next test that renames a snapshot)
		CheckDestroy: func(_ *terraform.State) error {
			if snapMocker != nil {
				snapMocker.UnPatch()
			}
			return nil
		},
	})
}

var SnapshotResourceConfig = FileSystemResourceConfigCommon + `
resource "powerscale_snapshot" "test" {
  # Required path to the filesystem to which the snapshot will be taken of
  path = "/ifs/tfacc_file_system_test"
  set_expires = "1 Day"
  depends_on = [powerscale_filesystem.file_system_test]
}
`

var SnapshotResourceConfigUpdate = FileSystemResourceConfigCommon + `
resource "powerscale_snapshot" "test" {
  path = "/ifs/tfacc_file_system_test"
  name = "tfacc_snapshot_1"
  set_expires = "1 Week"
  depends_on = [powerscale_filesystem.file_system_test]
}
`

var SnapshotResourceConfigExpires = FileSystemResourceConfigCommon + `
resource "powerscale_snapshot" "test" {
  path = "/ifs/tfacc_file_system_test"
  name = "tfacc_snapshot_1"
  expires = ` + snapshotNewExpiry + `
  depends_on = [powerscale_filesystem.file_system_test]
}
`

var SnapshotResourceConfigRename = FileSystemResourceConfigCommon + `
resource "powerscale_snapshot" "test" {
  path = "/ifs/tfacc_file_system_test"
  name = "tfacc_snapshot_2"
  depends_on = [powerscale_filesystem.file_system_test]
}
`

var SnapshotResourceConfigUpdateErrorPathModify = FileSystemResourceConfigCommon + `
resource "powerscale_snapshot" "test" {
  path = "/ifs/tfacc_file_system_test/shouldnt/update"
  name = "tfacc_snapshot_2"
  set_expires = "1 Day"
}
`

// Zone-aware snapshots (OneFS 9.16 and later): a snapshot and a schedule inside a zone with snapshot_zone_aware are
// managed by the System administrator through the 9.16 API, with their zone.
func TestAccSnapshotResourceZoneAware(t *testing.T) {
	if version, err := testAccSessionClient(t).GetOnefsVersion(); err != nil || version.IsLessThan("9.16.0") {
		t.Skip("zone-aware snapshots need OneFS 9.16 or later")
	}
	config := func(snapshotAware bool, name string) string {
		return ProviderConfig + fmt.Sprintf(`
resource "powerscale_accesszone" "aware" {
	name                = "tfaccSnapZone"
	groupnet            = "groupnet0"
	path                = "/ifs/tfaccSnapZone"
	create_path         = true
	snapshot_zone_aware = %t
}
resource "powerscale_filesystem" "aware" {
	directory_path = "/ifs/tfaccSnapZone"
	name           = "snap"
	owner          = { name = "admin" }
	group          = { name = "admin" }
	depends_on     = [powerscale_accesszone.aware]
}
resource "powerscale_snapshot" "aware" {
	path = powerscale_filesystem.aware.full_path
	name = "%s"
	zone = powerscale_accesszone.aware.name
}
resource "powerscale_snapshot_schedule" "aware" {
	name           = "tfacc_zone_schedule"
	path           = powerscale_filesystem.aware.full_path
	schedule       = "every 1 days"
	retention_time = "2 Hour(s)"
	zone           = powerscale_accesszone.aware.name
}
data "powerscale_snapshot" "aware" {
	filter {
		zone = powerscale_accesszone.aware.name
		name = powerscale_snapshot.aware.name
	}
}
data "powerscale_snapshot_schedule" "aware" {
	filter {
		zone  = powerscale_accesszone.aware.name
		names = [powerscale_snapshot_schedule.aware.name]
	}
}
`, snapshotAware, name)
	}
	snapshot, schedule := "powerscale_snapshot.aware", "powerscale_snapshot_schedule.aware"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: func(_ *terraform.State) error {
			_, _, _ = testAccSessionClient(t).PscaleOpenAPIClient.NamespaceApi.
				DeleteDirectory(context.Background(), "ifs/tfaccSnapZone").Recursive(true).Execute()
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: config(true, "tfacc_zone_snap"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(snapshot, "zone", "tfaccSnapZone"),
					resource.TestCheckResourceAttr(schedule, "zone", "tfaccSnapZone"),
					resource.TestCheckResourceAttr("data.powerscale_snapshot.aware", "snapshots_details.#", "1"),
					resource.TestCheckResourceAttr("data.powerscale_snapshot.aware", "snapshots_details.0.zone", "tfaccSnapZone"),
					resource.TestCheckResourceAttr("data.powerscale_snapshot_schedule.aware", "schedules.#", "1"),
				),
			},
			// a rename goes through the 9.16 API too
			{
				Config: config(true, "tfacc_zone_snap2"),
				Check:  resource.TestCheckResourceAttr(snapshot, "name", "tfacc_zone_snap2"),
			},
			{
				ResourceName: snapshot,
				ImportState:  true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					return "tfaccSnapZone:" + s.RootModule().Resources[snapshot].Primary.ID, nil
				},
				ImportStateVerify: true,
			},
			{
				ResourceName: schedule,
				ImportState:  true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					return "tfaccSnapZone:" + s.RootModule().Resources[schedule].Primary.ID, nil
				},
				ImportStateVerify: true,
			},
			// OneFS keeps snapshot_zone_aware while the zone has snapshots or schedules
			{
				Config:      config(false, "tfacc_zone_snap2"),
				ExpectError: regexp.MustCompile(`Cannot disable snapshot_zone_aware\s+while snapshots or\s+schedules exist`),
			},
			{
				Config: config(true, "tfacc_zone_snap2"),
				Check:  resource.TestCheckResourceAttr("powerscale_accesszone.aware", "snapshot_zone_aware", "true"),
			},
		},
	})
}
