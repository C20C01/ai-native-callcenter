// SPDX-License-Identifier: Apache-2.0

package flow

import (
	"fmt"
	"strings"
	"testing"
)

func TestNoInputTimeoutFollowsPhaseThenFlow(t *testing.T) {
	spec, err := Load([]byte(`{
		"id":"timing", "specVersion":"v2", "initialNode":"greet",
		"global":{"persona":"Bot", "noInputTimeoutSec":5},
		"nodes":{
			"greet":{"instruction":"Greet", "noInputTimeoutSec":3,
				"transitions":[{"on":"NO_INPUT","target":"follow"}]},
			"follow":{"instruction":"Continue"}
		}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngine(spec, "zh", nil, nil)
	if got := engine.NoInputTimeoutSec(); got != 3 {
		t.Fatalf("entry timeout = %d, want 3", got)
	}
	engine.OnNoInput()
	if got := engine.NoInputTimeoutSec(); got != 5 {
		t.Fatalf("next phase timeout = %d, want flow default 5", got)
	}
	spec.Global.NoInputTimeoutSec = nil
	if got := engine.NoInputTimeoutSec(); got != 0 {
		t.Fatalf("missing override = %d, want deployment fallback", got)
	}
}

func TestNoInputTimeoutValidation(t *testing.T) {
	for _, tc := range []struct {
		global, phase string
		wantField     string
	}{
		{"", "", ""},
		{`, "noInputTimeoutSec":1`, `, "noInputTimeoutSec":60`, ""},
		{`, "noInputTimeoutSec":0`, "", "global.noInputTimeoutSec"},
		{"", `, "noInputTimeoutSec":61`, "noInputTimeoutSec"},
	} {
		_, err := Load([]byte(fmt.Sprintf(`{
			"id":"timing","specVersion":"v2","initialNode":"greet",
			"global":{"persona":"Bot"%s},
			"nodes":{"greet":{"instruction":"Greet"%s}}
		}`, tc.global, tc.phase)))
		if tc.wantField == "" && err != nil || tc.wantField != "" && (err == nil || !strings.Contains(err.Error(), tc.wantField)) {
			t.Errorf("global %q, phase %q: error = %v, want field %q", tc.global, tc.phase, err, tc.wantField)
		}
	}
}
