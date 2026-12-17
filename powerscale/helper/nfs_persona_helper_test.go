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
	"reflect"
	"testing"
)

func TestCanonicalPersona(t *testing.T) {
	for in, want := range map[string]string{
		`USER:LAB\alice`:     "user:alice@lab",
		"USER:alice@LAB":     "user:alice@lab",
		"USER:nobody":        "user:nobody",
		`GROUP:LAB\Isilon-U`: "group:isilon-u@lab",
		"UID:20001":          "uid:20001",
		`LAB\alice`:          "alice@lab",
		"alice@LAB":          "alice@lab",
	} {
		if got := canonicalPersona(in); got != want {
			t.Errorf("canonicalPersona(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFloatNumber(t *testing.T) {
	got := FloatNumber(reflect.ValueOf(float32(1e-9))).ValueBigFloat().Text('g', 10)
	if got != "1e-09" {
		t.Errorf("float32 1e-9 became %s", got)
	}
	got = FloatNumber(reflect.ValueOf(2.5)).ValueBigFloat().Text('g', 10)
	if got != "2.5" {
		t.Errorf("float64 2.5 became %s", got)
	}
}
