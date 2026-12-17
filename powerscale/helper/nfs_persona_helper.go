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

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// nfsMappings are the user mapping attributes of NFS exports and export settings.
var nfsMappings = []string{"map_all", "map_failure", "map_non_root", "map_root"}

// KeepNfsMappingState adds UseStateForUnknown to the computed attributes nested in the NFS user mappings
// (map_all, map_failure, map_non_root, map_root) and to the mappings themselves: OneFS returns only the ids (and
// no map_all unless it is set), so name, type, primary_group, secondary_groups and map_all would otherwise be "known after apply" on every plan, and a configuration that matches the
// cluster (an imported one, for instance) would always plan an update.
func KeepNfsMappingState(attrs map[string]schema.Attribute) {
	for _, name := range nfsMappings {
		mapping, ok := attrs[name].(schema.SingleNestedAttribute)
		if !ok {
			continue
		}
		mapping.Attributes = keepNestedState(mapping.Attributes)
		if mapping.Computed {
			mapping.PlanModifiers = append(mapping.PlanModifiers, objectplanmodifier.UseStateForUnknown())
		}
		attrs[name] = mapping
	}
}

func keepNestedState(attrs map[string]schema.Attribute) map[string]schema.Attribute {
	out := make(map[string]schema.Attribute, len(attrs))
	for name, a := range attrs {
		switch v := a.(type) {
		case schema.StringAttribute:
			if v.Computed {
				v.PlanModifiers = append(v.PlanModifiers, stringplanmodifier.UseStateForUnknown())
			}
			out[name] = v
		case schema.BoolAttribute:
			if v.Computed {
				v.PlanModifiers = append(v.PlanModifiers, boolplanmodifier.UseStateForUnknown())
			}
			out[name] = v
		case schema.ListNestedAttribute:
			if v.Computed {
				v.PlanModifiers = append(v.PlanModifiers, listplanmodifier.UseStateForUnknown())
			}
			out[name] = v
		case schema.SingleNestedAttribute:
			v.Attributes = keepNestedState(v.Attributes)
			out[name] = v
		default:
			out[name] = a
		}
	}
	return out
}

// canonicalPersona puts a persona id in the form OneFS returns: "USER:LAB\alice" is stored and read back as
// "USER:alice@LAB". Case is not significant.
func canonicalPersona(id string) string {
	prefix, name, found := strings.Cut(id, ":")
	if !found {
		prefix, name = "", id
	}
	if domain, user, ok := strings.Cut(name, `\`); ok {
		name = user + "@" + domain
	}
	if prefix == "" {
		return strings.ToLower(name)
	}
	return strings.ToLower(prefix + ":" + name)
}

// keepConfiguredPersonaIDs keeps the configured persona ids of a mapping (user and primary_group) when OneFS
// returned the same identity in its own form, instead of reporting a change of the configured value.
func keepConfiguredPersonaIDs(configured, actual types.Object) types.Object {
	if configured.IsNull() || configured.IsUnknown() || actual.IsNull() || actual.IsUnknown() {
		return actual
	}
	cAttrs, aAttrs := configured.Attributes(), actual.Attributes()
	changed := false
	out := make(map[string]attr.Value, len(aAttrs))
	for k, v := range aAttrs {
		out[k] = v
	}
	for _, who := range []string{"user", "primary_group"} {
		c, ok1 := cAttrs[who].(types.Object)
		a, ok2 := aAttrs[who].(types.Object)
		if !ok1 || !ok2 || c.IsNull() || c.IsUnknown() || a.IsNull() || a.IsUnknown() {
			continue
		}
		cID, ok1 := c.Attributes()["id"].(types.String)
		aID, ok2 := a.Attributes()["id"].(types.String)
		if !ok1 || !ok2 || cID.IsNull() || cID.IsUnknown() || aID.IsNull() || cID.Equal(aID) {
			continue
		}
		if canonicalPersona(cID.ValueString()) != canonicalPersona(aID.ValueString()) {
			continue
		}
		inner := make(map[string]attr.Value, len(a.Attributes()))
		for k, v := range a.Attributes() {
			inner[k] = v
		}
		inner["id"] = cID
		obj, diags := types.ObjectValue(a.AttributeTypes(context.Background()), inner)
		if diags.HasError() {
			continue
		}
		out[who] = obj
		changed = true
	}
	if !changed {
		return actual
	}
	obj, diags := types.ObjectValue(actual.AttributeTypes(context.Background()), out)
	if diags.HasError() {
		return actual
	}
	return obj
}
