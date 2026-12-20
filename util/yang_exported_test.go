// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package util_test

import (
	"testing"

	"github.com/openconfig/goyang/pkg/yang"
	"github.com/openconfig/ygot/exampleoc"
	"github.com/openconfig/ygot/util"
)

// TestMemoFirstNonChoiceOrCaseSchema checks that, for every directory entry
// of the exampleoc schema, the memoized result equals FindFirstNonChoiceOrCase.
func TestMemoFirstNonChoiceOrCaseSchema(t *testing.T) {
	sch, err := exampleoc.Schema()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[*yang.Entry]bool{}
	n := 0
	var walk func(*yang.Entry)
	walk = func(e *yang.Entry) {
		if seen[e] {
			return
		}
		seen[e] = true
		if e.IsDir() {
			n++
			want := util.FindFirstNonChoiceOrCase(e)
			for i := 0; i < 2; i++ { // computed, then memoized.
				if !sameEntries(util.MemoFirstNonChoiceOrCase(e), want) {
					t.Errorf("%s: memoized result differs from FindFirstNonChoiceOrCase", e.Path())
				}
			}
		}
		for _, c := range e.Dir {
			walk(c)
		}
	}
	for _, e := range sch.SchemaTree {
		walk(e)
	}
	if n == 0 {
		t.Fatal("no directory entries found in schema")
	}
}

func sameEntries(got, want map[string]*yang.Entry) bool {
	for k, v := range want {
		if got[k] != v {
			return false
		}
	}
	return len(got) == len(want)
}
