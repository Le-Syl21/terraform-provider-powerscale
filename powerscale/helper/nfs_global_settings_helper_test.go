/*
Copyright (c) 2026 Dell Inc. or its subsidiaries. All Rights Reserved.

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

package helper

import (
	powerscale "dell/powerscale-go-client"
	"strings"
	"terraform-provider-powerscale/powerscale/models"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestNfsv4ConfigConflict(t *testing.T) {
	null, on, off := types.BoolNull(), types.BoolValue(true), types.BoolValue(false)
	for _, c := range []struct {
		name              string
		v4, v40, v41, v42 types.Bool
		want              string
	}{
		{"nfsv4 alone", on, null, null, null, ""},
		{"minor versions alone", null, off, on, null, ""},
		{"nfsv4 next to some minor versions", on, null, off, null, "set either nfsv4_enabled alone"},
		{"all four, consistent", on, off, on, off, ""},
		{"all four, all off", off, off, off, off, ""},
		{"all four, disagreeing", on, off, off, off, "disagrees"},
		{"unknown minor version", on, types.BoolUnknown(), off, off, ""},
	} {
		got := Nfsv4ConfigConflict(models.NfsGlobalSettingsModel{Nfsv4Enabled: c.v4, Nfsv40Enabled: c.v40,
			Nfsv41Enabled: c.v41, Nfsv42Enabled: c.v42})
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestKeepNfsv4MinorVersions(t *testing.T) {
	on, off := true, false
	s := powerscale.V14NfsSettingsGlobalSettings{Nfsv4Enabled: &on, Nfsv41Enabled: &off}
	KeepNfsv4MinorVersions(&s)
	if s.Nfsv4Enabled != nil || s.Nfsv41Enabled == nil {
		t.Errorf("nfsv4_enabled must be dropped next to a minor version: %+v", s)
	}
	s = powerscale.V14NfsSettingsGlobalSettings{Nfsv4Enabled: &on}
	KeepNfsv4MinorVersions(&s)
	if s.Nfsv4Enabled == nil {
		t.Errorf("nfsv4_enabled alone must be kept")
	}
}
