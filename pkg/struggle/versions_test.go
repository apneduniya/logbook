package struggle

import (
	"slices"
	"testing"
	"time"
)

// Every version this build runs has an engine that labels its results with
// that version; the current one is the newest, and a shipped version is
// listed once.
func TestRulesVersions(t *testing.T) {
	vs := RulesVersions()
	if len(vs) == 0 || vs[len(vs)-1] != RulesVersion {
		t.Fatalf("RulesVersions() = %v: the current version %s must be the newest", vs, RulesVersion)
	}
	for _, v := range vs {
		compute, ok := Engine(v)
		if !ok {
			t.Fatalf("no engine for rules %s", v)
		}
		if got := compute(Input{Window: Window{From: t0, To: t0.Add(time.Minute)}}).RulesVersion; got != v {
			t.Errorf("the engine of rules %s labels its results %s", v, got)
		}
	}
	if _, ok := Engine("v0"); ok {
		t.Error("an engine for unknown rules v0")
	}
	shipped := ShippedRulesVersions()
	if len(slices.Compact(slices.Sorted(slices.Values(shipped)))) != len(shipped) || !Shipped(RulesVersionV1) {
		t.Fatalf("ShippedRulesVersions() = %v", shipped)
	}
}
