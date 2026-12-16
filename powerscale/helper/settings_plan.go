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

package helper

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

// KeepUnconfiguredSettings adds UseStateForUnknown to every top-level Optional+Computed attribute:
// a setting left out of the configuration keeps the value OneFS reported, instead of turning
// "(known after apply)" on every update. Purely computed attributes (status, ids...) are left alone,
// as OneFS may change them as a consequence of the update. Use on resources whose Optional+Computed
// attributes are plain settings that OneFS does not rewrite on its own.
func KeepUnconfiguredSettings(attrs map[string]schema.Attribute) map[string]schema.Attribute {
	for name, a := range attrs {
		switch v := a.(type) {
		case schema.StringAttribute:
			if v.Optional && v.Computed {
				v.PlanModifiers = append(v.PlanModifiers, stringplanmodifier.UseStateForUnknown())
				attrs[name] = v
			}
		case schema.BoolAttribute:
			if v.Optional && v.Computed {
				v.PlanModifiers = append(v.PlanModifiers, boolplanmodifier.UseStateForUnknown())
				attrs[name] = v
			}
		case schema.Int64Attribute:
			if v.Optional && v.Computed {
				v.PlanModifiers = append(v.PlanModifiers, int64planmodifier.UseStateForUnknown())
				attrs[name] = v
			}
		case schema.ListAttribute:
			if v.Optional && v.Computed {
				v.PlanModifiers = append(v.PlanModifiers, listplanmodifier.UseStateForUnknown())
				attrs[name] = v
			}
		case schema.SetAttribute:
			if v.Optional && v.Computed {
				v.PlanModifiers = append(v.PlanModifiers, setplanmodifier.UseStateForUnknown())
				attrs[name] = v
			}
		}
	}
	return attrs
}
