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

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// requireOnCreate refuses at plan time a creation without the attributes OneFS only reads once, such as the path
// of a certificate file. They stay optional so that an imported object, whose paths OneFS never returns, still
// plans with the configuration Terraform generates for it.
func requireOnCreate(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, what string, names ...string) {
	if req.Plan.Raw.IsNull() || !req.State.Raw.IsNull() {
		return
	}
	for _, n := range names {
		var v types.String
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root(n), &v)...)
		if v.IsNull() {
			resp.Diagnostics.AddAttributeError(path.Root(n), "Missing "+n, n+" is needed to install the "+what+".")
		}
	}
}
