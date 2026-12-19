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
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

// ChangedWhenBothSet asks for a replace when an optional attribute changes from one value to another. Setting
// it for the first time, or leaving it out, keeps the object: OneFS applies its default (the System zone, for
// instance), which is the same object.
func ChangedWhenBothSet(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
	if req.PlanValue.IsNull() || req.PlanValue.IsUnknown() || req.StateValue.IsNull() || req.StateValue.IsUnknown() {
		return
	}
	resp.RequiresReplace = !strings.EqualFold(req.PlanValue.ValueString(), req.StateValue.ValueString())
}

// ChangedIdentityPersona asks for a replace when a configured user or group name names another identity than the
// one in the state. OneFS may store an Active Directory account in another form (LAB\alice comes back as
// alice@LAB), which is the same identity.
func ChangedIdentityPersona(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
	if req.ConfigValue.IsNull() || req.PlanValue.IsUnknown() || req.StateValue.IsNull() || req.StateValue.IsUnknown() {
		return
	}
	resp.RequiresReplace = !SameIdentityName(req.PlanValue.ValueString(), req.StateValue.ValueString())
}

// SameIdentityName tells whether two user or group names name the same identity: case-insensitive, and
// DOMAIN\name equal to name@DOMAIN.
func SameIdentityName(a, b string) bool {
	return canonicalPersona(a) == canonicalPersona(b)
}

// ChangedSinceCreate asks for a replace when a value only sent at creation changes, such as the path of a
// certificate file. OneFS never returns it: after an import the state has none, and the configured value is
// adopted without a replace.
func ChangedSinceCreate(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
	if req.StateValue.IsNull() || req.StateValue.IsUnknown() || req.PlanValue.IsUnknown() {
		return
	}
	resp.RequiresReplace = req.PlanValue.ValueString() != req.StateValue.ValueString()
}
